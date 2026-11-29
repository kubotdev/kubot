package diagnose

func DefaultRules() []Rule {
	return []Rule{
		PodCrashLoopRule{},
		PodOOMKilledRule{},
		PodImagePullRule{},
		PodPendingRule{},
		PodProbeFailingRule{},
		DeploymentUnavailableRule{},
		StatefulSetUnavailableRule{},
		DaemonSetUnavailableRule{},
		ServiceNoEndpointsRule{},
		PodMissingResourcesRule{},
		PodLowLimitRule{},
		PodNearLimitRule{},
		DeploymentResourceRiskRule{},
		DeploymentStalledRule{},
		DeploymentRolloutRecentRule{},
		ReplicaSetLeftoverRule{},
		PVCPendingRule{},
		PodMountFailureRule{},
		NodePressureRule{},
		NodeNotReadyRule{},
		IngressNoBackendsRule{},
		IngressClassRule{},
		IngressTLSSecretRule{},
		JobFailedRule{},
		CronJobFailingRule{},
		CronJobSuspendedRule{},
		PodHostAccessRule{},
		WorkloadRootRule{},
		HPAAtMaxRule{},
		HPANoopRule{},
		PDBBlockingRule{},
		PDBNoMatchRule{},
		PVCUnusedRule{},
		ConfigMapUnusedRule{},
		SecretUnusedRule{},
	}
}

// Every subsystem the rules read — `checked` must not claim fewer.
func CheckedSubsystems() []string {
	return []string{
		"pods", "deployments", "replicasets", "statefulsets", "daemonsets",
		"services", "endpointslices", "ingresses", "ingressclasses",
		"jobs", "cronjobs", "nodes", "events", "secrets", "configmaps",
		"serviceaccounts", "pvcs", "hpas", "pdbs",
	}
}
