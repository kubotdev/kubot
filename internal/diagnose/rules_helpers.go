package diagnose

import (
	corev1 "k8s.io/api/core/v1"
)

// The terminated state if the container was OOMKilled, else nil.
func oomTerm(cs corev1.ContainerStatus) *corev1.ContainerStateTerminated {
	if cs.State.Terminated != nil && cs.State.Terminated.Reason == "OOMKilled" {
		return cs.State.Terminated
	}
	if cs.LastTerminationState.Terminated != nil &&
		cs.LastTerminationState.Terminated.Reason == "OOMKilled" {
		return cs.LastTerminationState.Terminated
	}
	return nil
}

// App + init statuses: an init container crashlooping leaves ContainerStatuses empty.
func allContainerStatuses(p *corev1.Pod) []corev1.ContainerStatus {
	out := make([]corev1.ContainerStatus, 0, len(p.Status.ContainerStatuses)+len(p.Status.InitContainerStatuses))
	out = append(out, p.Status.ContainerStatuses...)
	out = append(out, p.Status.InitContainerStatuses...)
	return out
}

// Spec containers + init containers, matching allContainerStatuses.
func allContainers(p *corev1.Pod) []corev1.Container {
	out := make([]corev1.Container, 0, len(p.Spec.Containers)+len(p.Spec.InitContainers))
	out = append(out, p.Spec.Containers...)
	out = append(out, p.Spec.InitContainers...)
	return out
}
