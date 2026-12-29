// Copyright 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package phaseevents

import (
	"strings"
	"testing"
	"unicode/utf8"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/events"
)

func TestRecord(t *testing.T) {
	tests := []struct {
		name          string
		previousPhase string
		phase         string
		message       string
		eventType     string
		wantEvents    []string
	}{
		{
			name:          "phase change",
			previousPhase: "Ready",
			phase:         "Unschedulable",
			message:       "Scheduler is not ready",
			eventType:     corev1.EventTypeWarning,
			wantEvents:    []string{"Warning Unschedulable Phase changed from Ready to Unschedulable: Scheduler is not ready"},
		},
		{
			name:       "first phase of a new object",
			phase:      "Ready",
			eventType:  corev1.EventTypeNormal,
			wantEvents: []string{"Normal Ready Phase set to Ready"},
		},
		{
			name:          "same phase",
			previousPhase: "Ready",
			phase:         "Ready",
			message:       "a different message",
			eventType:     corev1.EventTypeNormal,
		},
		{
			name:          "no phase",
			previousPhase: "Ready",
			eventType:     corev1.EventTypeNormal,
		},
		{
			name:          "message containing a format verb",
			previousPhase: "Ready",
			phase:         "NotReady",
			message:       "100%s done",
			eventType:     corev1.EventTypeWarning,
			wantEvents:    []string{"Warning NotReady Phase changed from Ready to NotReady: 100%s done"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := events.NewFakeRecorder(10)
			object := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "object"}}

			Record(recorder, object, tt.eventType, tt.previousPhase, tt.phase, tt.message)

			close(recorder.Events)
			var got []string
			for event := range recorder.Events {
				got = append(got, event)
			}
			if strings.Join(got, "\n") != strings.Join(tt.wantEvents, "\n") {
				t.Errorf("events = %q, want %q", got, tt.wantEvents)
			}
		})
	}
}

func TestNoteTruncation(t *testing.T) {
	tests := []struct {
		name    string
		message string
	}{
		{name: "ASCII", message: strings.Repeat("x", 2*NoteLimit)},
		{name: "multi-byte characters across the limit", message: strings.Repeat("é", NoteLimit)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			note := Note("Ready", "NotReady", tt.message)

			if len(note) > NoteLimit {
				t.Errorf("len(note) = %d, want at most %d", len(note), NoteLimit)
			}
			if !utf8.ValidString(note) {
				t.Errorf("note is not valid UTF-8")
			}
			if !strings.HasPrefix(note, "Phase changed from Ready to NotReady: ") {
				t.Errorf("note lost its prefix: %q", note[:64])
			}
			if !strings.HasSuffix(note, truncationSuffix) {
				t.Errorf("note does not end with %q", truncationSuffix)
			}
		})
	}
}

func TestNoteWithinLimitIsUnchanged(t *testing.T) {
	message := strings.Repeat("x", NoteLimit-len("Phase changed from Ready to NotReady: "))

	note := Note("Ready", "NotReady", message)

	if len(note) != NoteLimit || strings.HasSuffix(note, truncationSuffix) {
		t.Errorf("a note of exactly %d bytes was changed: len %d", NoteLimit, len(note))
	}
}
