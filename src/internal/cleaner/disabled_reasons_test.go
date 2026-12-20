package cleaner

import (
	"testing"
	"time"

	"github.com/juniyadi/k8s-pod-cleanup/internal/config"
	"github.com/juniyadi/k8s-pod-cleanup/internal/metrics"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestEvaluatePodDisabledReasons(t *testing.T) {
	now := time.Date(2026, 9, 3, 12, 0, 0, 0, time.UTC)
	old := metav1.Time{Time: now.Add(-10 * time.Minute)}

	crashLoop := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "crash", CreationTimestamp: old},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
			Conditions: []corev1.PodCondition{
				{Type: corev1.PodReady, Status: corev1.ConditionFalse, LastTransitionTime: old},
			},
			ContainerStatuses: []corev1.ContainerStatus{{
				Name:         "app",
				RestartCount: 5,
				State:        corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"}},
			}},
		},
	}
	unready := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "unready", CreationTimestamp: old},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
			Conditions: []corev1.PodCondition{
				{Type: corev1.PodReady, Status: corev1.ConditionFalse, LastTransitionTime: old},
			},
		},
	}
	pending := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "pending", CreationTimestamp: old},
		Status:     corev1.PodStatus{Phase: corev1.PodPending},
	}
	failed := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "failed", CreationTimestamp: old},
		Status:     corev1.PodStatus{Phase: corev1.PodFailed},
	}
	terminating := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "terminating", CreationTimestamp: old, DeletionTimestamp: &old},
		Status:     corev1.PodStatus{Phase: corev1.PodRunning},
	}

	tests := []struct {
		name         string
		pod          *corev1.Pod
		disabled     []string
		shouldDelete bool
	}{
		{"crashloop deleted by default", crashLoop, nil, true},
		{"crashloop with crash reason disabled still falls to unready", crashLoop, []string{metrics.ReasonCrashOrImage}, true},
		{"crashloop with crash and unready disabled is kept", crashLoop, []string{metrics.ReasonCrashOrImage, metrics.ReasonUnready}, false},
		{"unready deleted by default", unready, nil, true},
		{"unready disabled is kept", unready, []string{metrics.ReasonUnready}, false},
		{"pending deleted by default", pending, nil, true},
		{"pending disabled is kept", pending, []string{metrics.ReasonPendingStalled}, false},
		{"failed deleted by default", failed, nil, true},
		{"failed disabled is kept", failed, []string{metrics.ReasonFailedOrEvicted}, false},
		{"terminating deleted by default", terminating, nil, true},
		{"terminating disabled is kept", terminating, []string{metrics.ReasonTerminatingStuck}, false},
		{"disabling an unrelated reason keeps the rule active", failed, []string{metrics.ReasonUnready}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			disabled := map[string]bool{}
			for _, r := range tt.disabled {
				disabled[r] = true
			}
			cfg := &config.Config{
				ThresholdDuration:    5 * time.Minute,
				TerminationThreshold: 5 * time.Minute,
				RestartThreshold:     3,
				IgnoreAnnotation:     "cleanup.k8s.io/ignore",
				DisabledReasons:      disabled,
			}
			c := NewCleaner(fake.NewSimpleClientset(), cfg)
			c.SetNow(func() time.Time { return now })

			got := c.EvaluatePod(tt.pod)
			if got.ShouldDelete != tt.shouldDelete {
				t.Fatalf("ShouldDelete = %v, want %v (reason: %s)", got.ShouldDelete, tt.shouldDelete, got.Reason)
			}
		})
	}
}
