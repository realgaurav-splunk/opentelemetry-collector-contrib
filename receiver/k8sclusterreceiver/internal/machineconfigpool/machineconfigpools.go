// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package machineconfigpool // import "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/k8sclusterreceiver/internal/machineconfigpool"

import (
	mcfgv1 "github.com/openshift/api/machineconfiguration/v1"
	"go.opentelemetry.io/collector/pdata/pcommon"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/k8sclusterreceiver/internal/metadata"
)

// RecordMetrics records metrics from a MachineConfigPool object
func RecordMetrics(mb *metadata.MetricsBuilder, mcp *mcfgv1.MachineConfigPool, ts pcommon.Timestamp) {
	// Record count metrics
	mb.RecordOpenshiftMachineconfigpoolDegradedMachineCountDataPoint(ts, int64(mcp.Status.DegradedMachineCount))
	mb.RecordOpenshiftMachineconfigpoolMachineCountDataPoint(ts, int64(mcp.Status.MachineCount))
	mb.RecordOpenshiftMachineconfigpoolReadyMachineCountDataPoint(ts, int64(mcp.Status.ReadyMachineCount))
	mb.RecordOpenshiftMachineconfigpoolUnavailableMachineCountDataPoint(ts, int64(mcp.Status.UnavailableMachineCount))
	mb.RecordOpenshiftMachineconfigpoolUpdatedMachineCountDataPoint(ts, int64(mcp.Status.UpdatedMachineCount))

	// Set resource attributes
	rb := mb.NewResourceBuilder()
	rb.SetOpenshiftMachineconfigpoolName(mcp.Name)
	rb.SetOpenshiftMachineconfigpoolUID(string(mcp.UID))
	if mcp.Spec.Paused {
		rb.SetOpenshiftMachineconfigpoolPaused(mcp.Spec.Paused)
	}

	// Emit metrics with resource context
	mb.EmitForResource(metadata.WithResource(rb.Emit()))
}
