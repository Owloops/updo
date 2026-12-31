package simple

import "testing"

func TestStartMultiTargetMonitoringWithErrorRequiresTargets(t *testing.T) {
	if _, err := StartMultiTargetMonitoringWithError(nil, MonitoringOptions{}); err == nil {
		t.Fatal("StartMultiTargetMonitoringWithError() accepted no targets")
	}
}
