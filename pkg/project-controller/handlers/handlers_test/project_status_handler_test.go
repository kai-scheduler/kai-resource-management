// Copyright 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package handlers_test

import (
	"context"
	"errors"
	"strings"

	kaiv1alpha1 "github.com/kai-scheduler/kai-resource-management-api/kai/v1alpha1"
	phaseevents "github.com/kai-scheduler/kai-resource-management/pkg/common/phase-events"
	"github.com/kai-scheduler/kai-resource-management/pkg/project-controller/handlers"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
)

var _ = Describe("Project phase Events", func() {
	type statusUpdate struct {
		previousPhase     kaiv1alpha1.ProjectPhase
		previousMessage   string
		conditions        []kaiv1alpha1.ProjectCondition
		conditionsChanged bool
		onDeletion        bool
		patchFails        bool
		wantEvents        []string
	}

	condition := func(conditionType kaiv1alpha1.ProjectConditionType, status corev1.ConditionStatus,
		reason handlers.ProjectConditionReason) kaiv1alpha1.ProjectCondition {
		return kaiv1alpha1.ProjectCondition{Type: conditionType, Status: status, Reason: string(reason)}
	}
	allReady := []kaiv1alpha1.ProjectCondition{
		condition(kaiv1alpha1.NamespaceReady, corev1.ConditionTrue, ""),
		condition(kaiv1alpha1.QueuesReady, corev1.ConditionTrue, ""),
	}
	queuesFailed := []kaiv1alpha1.ProjectCondition{
		condition(kaiv1alpha1.NamespaceReady, corev1.ConditionTrue, ""),
		condition(kaiv1alpha1.QueuesReady, corev1.ConditionFalse, handlers.QueuesHandlerFailed),
	}
	namespaceAndQueuesFailed := []kaiv1alpha1.ProjectCondition{
		condition(kaiv1alpha1.NamespaceReady, corev1.ConditionFalse, handlers.NamespaceGetFailed),
		condition(kaiv1alpha1.QueuesReady, corev1.ConditionFalse, handlers.QueuesHandlerFailed),
	}

	newHandler := func(project *kaiv1alpha1.Project, patchFails bool) (handlers.ProjectStatusHandler, *events.FakeRecorder) {
		builder := fake.NewClientBuilder().WithScheme(scheme).
			WithObjects(project.DeepCopy()).WithStatusSubresource(&kaiv1alpha1.Project{})
		if patchFails {
			builder = builder.WithInterceptorFuncs(interceptor.Funcs{
				SubResourcePatch: func(_ context.Context, _ client.Client, _ string, _ client.Object,
					_ client.Patch, _ ...client.SubResourcePatchOption) error {
					return errors.New("status patch rejected")
				},
			})
		}
		recorder := events.NewFakeRecorder(10)
		return handlers.NewProjectStatusHandler(builder.Build(), recorder), recorder
	}

	recordedEvents := func(recorder *events.FakeRecorder) []string {
		close(recorder.Events)
		var recorded []string
		for event := range recorder.Events {
			recorded = append(recorded, event)
		}
		return recorded
	}

	newProject := func(phase kaiv1alpha1.ProjectPhase, message string,
		conditions []kaiv1alpha1.ProjectCondition) *kaiv1alpha1.Project {
		return &kaiv1alpha1.Project{
			ObjectMeta: metav1.ObjectMeta{Name: "research"},
			Status: kaiv1alpha1.ProjectStatus{
				// A set namespace spares the handler looking one up.
				Namespace:  "runai-research",
				Phase:      phase,
				Message:    message,
				Conditions: conditions,
			},
		}
	}

	DescribeTable("reconciling a project's status",
		func(update statusUpdate) {
			project := newProject(update.previousPhase, update.previousMessage, update.conditions)
			handler, recorder := newHandler(project, update.patchFails)

			var err error
			if update.onDeletion {
				err = handler.ReconcileStatusOnDeletion(context.Background(), project, update.conditionsChanged)
			} else {
				err = handler.ReconcileStatus(context.Background(), project, update.conditionsChanged)
			}

			if update.patchFails {
				Expect(err).To(HaveOccurred())
			} else {
				Expect(err).NotTo(HaveOccurred())
			}
			if len(update.wantEvents) == 0 {
				Expect(recordedEvents(recorder)).To(BeEmpty())
			} else {
				Expect(recordedEvents(recorder)).To(Equal(update.wantEvents))
			}
		},
		Entry("a change to NotReady is a Warning naming both phases and the failed handler", statusUpdate{
			previousPhase:     kaiv1alpha1.Ready,
			conditions:        queuesFailed,
			conditionsChanged: true,
			wantEvents:        []string{"Warning NotReady Phase changed from Ready to NotReady: QueuesHandlerFailed"},
		}),
		Entry("a recovery to Ready is Normal", statusUpdate{
			previousPhase:     kaiv1alpha1.NotReady,
			previousMessage:   string(handlers.QueuesHandlerFailed),
			conditions:        allReady,
			conditionsChanged: true,
			wantEvents:        []string{"Normal Ready Phase changed from NotReady to Ready"},
		}),
		Entry("the first phase of a new project is set, not changed", statusUpdate{
			conditions:        allReady,
			conditionsChanged: true,
			wantEvents:        []string{"Normal Ready Phase set to Ready"},
		}),
		Entry("Deleting is Normal", statusUpdate{
			previousPhase:     kaiv1alpha1.Ready,
			conditions:        queuesFailed,
			conditionsChanged: true,
			onDeletion:        true,
			wantEvents:        []string{"Normal Deleting Phase changed from Ready to Deleting: QueuesHandlerFailed"},
		}),
		Entry("a deletion with nothing blocking it is Deleting, not Ready", statusUpdate{
			previousPhase:     kaiv1alpha1.Ready,
			conditions:        allReady,
			conditionsChanged: true,
			onDeletion:        true,
			wantEvents:        []string{"Normal Deleting Phase changed from Ready to Deleting"},
		}),
		Entry("a deletion of a healthy project is Deleting even when no condition changed", statusUpdate{
			previousPhase: kaiv1alpha1.Ready,
			conditions:    allReady,
			onDeletion:    true,
			wantEvents:    []string{"Normal Deleting Phase changed from Ready to Deleting"},
		}),
		Entry("a deletion already Deleting with no condition change emits nothing", statusUpdate{
			previousPhase: handlers.PhaseDeleting,
			conditions:    allReady,
			onDeletion:    true,
		}),
		Entry("a deletion whose blockers clear stays Deleting and emits nothing", statusUpdate{
			previousPhase:     handlers.PhaseDeleting,
			previousMessage:   string(handlers.QueuesHandlerFailed),
			conditions:        allReady,
			conditionsChanged: true,
			onDeletion:        true,
		}),
		Entry("a new failure in the same phase emits nothing", statusUpdate{
			previousPhase:     kaiv1alpha1.NotReady,
			previousMessage:   string(handlers.QueuesHandlerFailed),
			conditions:        namespaceAndQueuesFailed,
			conditionsChanged: true,
		}),
		Entry("unchanged conditions emit nothing", statusUpdate{
			previousPhase: kaiv1alpha1.Ready,
			conditions:    allReady,
		}),
		Entry("a failed status patch emits nothing", statusUpdate{
			previousPhase:     kaiv1alpha1.Ready,
			conditions:        queuesFailed,
			conditionsChanged: true,
			patchFails:        true,
		}),
	)

	It("keeps a project Deleting, with no message, once nothing blocks its deletion", func() {
		project := newProject(handlers.PhaseDeleting, string(handlers.QueuesHandlerFailed), allReady)
		handler, _ := newHandler(project, false)

		Expect(handler.ReconcileStatusOnDeletion(context.Background(), project, true)).To(Succeed())

		Expect(project.Status.Phase).To(Equal(kaiv1alpha1.ProjectPhase(handlers.PhaseDeleting)))
		Expect(project.Status.Message).To(BeEmpty())
	})

	It("truncates a long message to the Events API note limit", func() {
		failed := []kaiv1alpha1.ProjectCondition{}
		for range 100 {
			failed = append(failed, condition(kaiv1alpha1.QueuesReady, corev1.ConditionFalse,
				handlers.QueuesHandlerFailed))
		}
		project := newProject(kaiv1alpha1.Ready, "", failed)
		handler, recorder := newHandler(project, false)

		Expect(handler.ReconcileStatus(context.Background(), project, true)).To(Succeed())

		recorded := recordedEvents(recorder)
		Expect(recorded).To(HaveLen(1))
		note := strings.TrimPrefix(recorded[0], "Warning NotReady ")
		Expect(len(note)).To(Equal(phaseevents.NoteLimit))
		Expect(note).To(HavePrefix("Phase changed from Ready to NotReady: QueuesHandlerFailed, "))
		Expect(note).To(HaveSuffix("..."))
	})
})
