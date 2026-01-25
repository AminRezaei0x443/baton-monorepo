package multihop

import (
	"strings"
)

const (
	VALIDATORS_POLICY = "validators"
	BATON_ID_POLICY   = "batonid"

	VALIDATORS_POLICY_BLK_TIMEOUT = uint64(0)
)

type Policy struct {
	PolicyType string
	Metric     string
}

// Callback policy data types
type ValidatorCallback struct {
	BlockDelta uint64
}

func checkVersion(version string) (policies []Policy) {
	var version_split []string
	policies = make([]Policy, 0)

	// Get each of the versions
	// of format "version1:metric/version2:metric..."
	version_split = strings.Split(version, "/")

	// Make sure that the correct versions are given
	for _, v := range version_split {
		v_split := strings.Split(strings.TrimSpace(v), ":")
		if len(v_split) >= 2 {
			policies = append(policies, Policy{
				PolicyType: v_split[0],
				Metric:     v_split[1],
			})
		}
	}

	return policies
}

func isRequestingPolicyType(version string, policy_type string) (found bool, metric string) {
	policies := checkVersion(version)
	for _, p := range policies {
		if p.PolicyType == policy_type {
			return true, p.Metric
		}
	}

	return false, ""
}
