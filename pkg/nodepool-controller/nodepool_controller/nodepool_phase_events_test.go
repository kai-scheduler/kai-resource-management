// Copyright 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package nodepool_controller

import (
	"context"
	"errors"
	"strings"

	"github.com/kai-scheduler/kai-resource-management-api/kai/v1alpha1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	phaseevents "github.com/kai-scheduler/kai-resource-management/pkg/common/phase-events"
	"github.com/kai-scheduler/kai-resource-management/pkg/nodepool-controller/common"
)

var _ = Describe("NodePool phase Events", func() {
	type statusUpdate struct {
		previous   v1alpha1.NodePoolStatus
		updated    v1alpha1.NodePoolStatus
		patchFails bool
		wantEvents []string
	}

	recordedEvents := func(recorder *events.FakeRecorder) []string {
		close(recorder.Events)
		var recorded []string
		for event := range recorder.Events {
			recorded = append(recorded, event)
		}
		return recorded
	}

	DescribeTable("updateNodePoolStatusIfNeeded",
		func(update statusUpdate) {
			scheme := runtime.NewScheme()
			Expect(v1alpha1.AddToScheme(scheme)).To(Succeed())

			nodePool := &v1alpha1.NodePool{
				ObjectMeta: metav1.ObjectMeta{Name: "h100"},
				Status:     update.previous,
			}
			builder := fake.NewClientBuilder().WithScheme(scheme).
				WithObjects(nodePool.DeepCopy()).WithStatusSubresource(&v1alpha1.NodePool{})
			if update.patchFails {
				builder = builder.WithInterceptorFuncs(interceptor.Funcs{
					SubResourcePatch: func(_ context.Context, _ client.Client, _ string, _ client.Object,
						_ client.Patch, _ ...client.SubResourcePatchOption) error {
						return errors.New("status patch rejected")
					},
				})
			}
			recorder := events.NewFakeRecorder(10)
			npc := NewNodePoolController(builder.Build(), scheme, &common.NodePoolControllerParams{}, recorder)

			nodePoolWithUpdatedStatus := nodePool.DeepCopy()
			nodePoolWithUpdatedStatus.Status = update.updated
			err := npc.updateNodePoolStatusIfNeeded(context.Background(), nodePoolWithUpdatedStatus, nodePool)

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
		Entry("a change to Unschedulable is a Warning naming both phases and the message", statusUpdate{
			previous: v1alpha1.NodePoolStatus{Phase: v1alpha1.NodePoolReady},
			updated: v1alpha1.NodePoolStatus{
				Phase: v1alpha1.NodePoolUnschedulable, Message: common.SchedulerNotReadyMessage,
			},
			wantEvents: []string{
				"Warning Unschedulable Phase changed from Ready to Unschedulable: " + common.SchedulerNotReadyMessage,
			},
		}),
		Entry("a change to MissingPrerequisites is a Warning", statusUpdate{
			previous:   v1alpha1.NodePoolStatus{Phase: v1alpha1.NodePoolReady},
			updated:    v1alpha1.NodePoolStatus{Phase: v1alpha1.NodePoolMissingPrerequisites},
			wantEvents: []string{"Warning MissingPrerequisites Phase changed from Ready to MissingPrerequisites"},
		}),
		Entry("a recovery to Ready is Normal", statusUpdate{
			previous:   v1alpha1.NodePoolStatus{Phase: v1alpha1.NodePoolUnschedulable},
			updated:    v1alpha1.NodePoolStatus{Phase: v1alpha1.NodePoolReady},
			wantEvents: []string{"Normal Ready Phase changed from Unschedulable to Ready"},
		}),
		Entry("Empty is Normal, since it is not an error", statusUpdate{
			previous:   v1alpha1.NodePoolStatus{Phase: v1alpha1.NodePoolReady},
			updated:    v1alpha1.NodePoolStatus{Phase: v1alpha1.NodePoolEmpty},
			wantEvents: []string{"Normal Empty Phase changed from Ready to Empty"},
		}),
		Entry("Deleting is Normal", statusUpdate{
			previous:   v1alpha1.NodePoolStatus{Phase: v1alpha1.NodePoolReady},
			updated:    v1alpha1.NodePoolStatus{Phase: v1alpha1.NodePoolDeleting, Message: common.ErrorDeletingMessage},
			wantEvents: []string{"Normal Deleting Phase changed from Ready to Deleting: " + common.ErrorDeletingMessage},
		}),
		Entry("the first phase of a new node pool is set, not changed", statusUpdate{
			updated:    v1alpha1.NodePoolStatus{Phase: v1alpha1.NodePoolEmpty},
			wantEvents: []string{"Normal Empty Phase set to Empty"},
		}),
		Entry("a new message in the same phase emits nothing", statusUpdate{
			previous: v1alpha1.NodePoolStatus{Phase: v1alpha1.NodePoolUnschedulable, Message: "node-a is not ready"},
			updated:  v1alpha1.NodePoolStatus{Phase: v1alpha1.NodePoolUnschedulable, Message: "node-b is not ready"},
		}),
		Entry("an unchanged status emits nothing", statusUpdate{
			previous: v1alpha1.NodePoolStatus{Phase: v1alpha1.NodePoolReady},
			updated:  v1alpha1.NodePoolStatus{Phase: v1alpha1.NodePoolReady},
		}),
		Entry("a failed status patch emits nothing", statusUpdate{
			previous:   v1alpha1.NodePoolStatus{Phase: v1alpha1.NodePoolReady},
			updated:    v1alpha1.NodePoolStatus{Phase: v1alpha1.NodePoolUnschedulable},
			patchFails: true,
		}),
	)

	It("truncates a long message to the Events API note limit", func() {
		scheme := runtime.NewScheme()
		Expect(v1alpha1.AddToScheme(scheme)).To(Succeed())
		nodePool := &v1alpha1.NodePool{
			ObjectMeta: metav1.ObjectMeta{Name: "h100"},
			Status:     v1alpha1.NodePoolStatus{Phase: v1alpha1.NodePoolReady},
		}
		k8sClient := fake.NewClientBuilder().WithScheme(scheme).
			WithObjects(nodePool.DeepCopy()).WithStatusSubresource(&v1alpha1.NodePool{}).Build()
		recorder := events.NewFakeRecorder(10)
		npc := NewNodePoolController(k8sClient, scheme, &common.NodePoolControllerParams{}, recorder)

		nodePoolWithUpdatedStatus := nodePool.DeepCopy()
		nodePoolWithUpdatedStatus.Status = v1alpha1.NodePoolStatus{
			Phase:   v1alpha1.NodePoolUnschedulable,
			Message: strings.Repeat("node-a, ", 500),
		}
		Expect(npc.updateNodePoolStatusIfNeeded(context.Background(), nodePoolWithUpdatedStatus, nodePool)).To(Succeed())

		recorded := recordedEvents(recorder)
		Expect(recorded).To(HaveLen(1))
		note := strings.TrimPrefix(recorded[0], "Warning Unschedulable ")
		Expect(len(note)).To(Equal(phaseevents.NoteLimit))
		Expect(note).To(HavePrefix("Phase changed from Ready to Unschedulable: node-a, "))
		Expect(note).To(HaveSuffix("..."))
	})
})
