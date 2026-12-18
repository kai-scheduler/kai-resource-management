// Copyright 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

// Package phaseevents records an Event each time a KRM object's status phase changes, so
// `kubectl describe` shows why a NodePool or Project moved to its current phase.
package phaseevents

import (
	"fmt"
	"unicode/utf8"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
)

const (
	Action = "UpdatePhase"

	// NoteLimit is the events.k8s.io/v1 limit on an Event's note: the API server rejects
	// longer notes, and client-go does not shorten them.
	NoteLimit = 1024

	truncationSuffix = "..."
)

// Record emits one Event on object when its phase changed, and nothing otherwise. The
// reason is the new phase, so `kubectl get events --field-selector reason=<phase>` finds
// every object that entered it.
func Record(recorder events.EventRecorder, object runtime.Object, eventType string,
	previousPhase, phase, message string) {
	if phase == "" || phase == previousPhase {
		return
	}
	// The note is passed as an argument, not a format, because a status message may contain '%'.
	recorder.Eventf(object, nil, eventType, phase, Action, "%s", Note(previousPhase, phase, message))
}

func Note(previousPhase, phase, message string) string {
	note := fmt.Sprintf("Phase set to %s", phase)
	if previousPhase != "" {
		note = fmt.Sprintf("Phase changed from %s to %s", previousPhase, phase)
	}
	if message != "" {
		note += ": " + message
	}
	return truncate(note, NoteLimit)
}

// truncate cuts s to at most limit bytes without splitting a UTF-8 character.
func truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	cut := limit - len(truncationSuffix)
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + truncationSuffix
}
