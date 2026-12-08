package order

import "quantmesh/execution"

// ObserveLongGridExposure is intentionally separate from ExposureSnapshot,
// which refreshes marks and may initiate cancellation.
func (oe *ExchangeOrderExecutor) ObserveLongGridExposure() *execution.GridExposureEvidence {
	if oe == nil || oe.exposureBook == nil {
		return nil
	}
	evidence := oe.exposureBook.ObserveLongGridExposure()
	return &evidence
}
