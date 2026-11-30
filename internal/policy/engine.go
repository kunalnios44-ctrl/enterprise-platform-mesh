
package policy

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
)

const (
	ClassificationPublic    = "public"
	ClassificationPII       = "pii"
	ClassificationFinancial = "financial"
)

// WorkloadSpec describes a workload requesting governance approval.
type WorkloadSpec struct {
	TenantID           string   `json:"tenant_id"`
	WorkloadID         string   `json:"workload_id"`
	Region             string   `json:"region"`
	AllowedRegions     []string `json:"allowed_regions"`
	MTLSEnabled        bool     `json:"mtls_enabled"`
	ImageSigned        bool     `json:"image_signed"`
	EstimatedMonthly   float64  `json:"estimated_monthly_eur"`
	MonthlyBudgetCap   float64  `json:"monthly_budget_cap_eur"`
	DataClassification string   `json:"data_classification"`
}

// Decision captures the deterministic policy outcome.
type Decision struct {
	Allowed    bool     `json:"allowed"`
	Violations []string `json:"violations,omitempty"`
	Summary    string   `json:"summary"`
}

// Engine evaluates workload governance policies.
type Engine struct {
	allowedEURegions []string
	requireMTLS      bool
	requireSignedImg bool
}

var defaultEURegions = []string{
	"eu-north-1",
	"eu-central-1",
	"eu-west-1",
}

// NewEngine creates a policy engine with normalized region allowlists.
func NewEngine(
	allowedEURegions []string,
	requireMTLS bool,
	requireSignedImg bool,
) (*Engine, error) {

	regions := allowedEURegions
	if len(regions) == 0 {
		regions = defaultEURegions
	}

	normalized := make([]string, 0, len(regions))

	for _, region := range regions {
		clean := strings.TrimSpace(strings.ToLower(region))

		if clean == "" {
			return nil, errors.New("region name cannot be empty")
		}

		if !slices.Contains(normalized, clean) {
			normalized = append(normalized, clean)
		}
	}

	return &Engine{
		allowedEURegions: normalized,
		requireMTLS:      requireMTLS,
		requireSignedImg: requireSignedImg,
	}, nil
}

// Evaluate validates workload governance requirements.
func (e *Engine) Evaluate(spec WorkloadSpec) (Decision, error) {

	if e == nil {
		return Decision{}, errors.New("policy engine is nil")
	}

	if strings.TrimSpace(spec.TenantID) == "" ||
		strings.TrimSpace(spec.WorkloadID) == "" {
		return Decision{}, errors.New("tenant_id and workload_id are required")
	}

	if strings.TrimSpace(spec.Region) == "" {
		return Decision{}, errors.New("region is required")
	}

	if math.IsNaN(spec.EstimatedMonthly) ||
		math.IsInf(spec.EstimatedMonthly, 0) ||
		spec.EstimatedMonthly < 0 {
		return Decision{}, errors.New(
			"estimated monthly cost must be finite and non-negative",
		)
	}

	if math.IsNaN(spec.MonthlyBudgetCap) ||
		math.IsInf(spec.MonthlyBudgetCap, 0) ||
		spec.MonthlyBudgetCap < 0 {
		return Decision{}, errors.New(
			"monthly budget cap must be finite and non-negative",
		)
	}

	normalizedTenantRegions := make([]string, 0, len(spec.AllowedRegions))

	for _, region := range spec.AllowedRegions {
		clean := strings.TrimSpace(strings.ToLower(region))

		if clean == "" {
			return Decision{}, errors.New(
				"allowed_regions entries must be non-empty",
			)
		}

		if !slices.Contains(normalizedTenantRegions, clean) {
			normalizedTenantRegions = append(normalizedTenantRegions, clean)
		}
	}

	region := strings.TrimSpace(strings.ToLower(spec.Region))

	classification := strings.TrimSpace(
		strings.ToLower(spec.DataClassification),
	)

	if classification == "" {
		classification = ClassificationPublic
	}

	var violations []string

	// 1. Data classification controls.
	switch classification {

	case ClassificationPublic:
		// Baseline controls apply.

	case ClassificationPII:
		if !spec.MTLSEnabled {
			violations = append(violations,
				"classification violation: pii workloads require mTLS enabled")
		}

		if !spec.ImageSigned {
			violations = append(violations,
				"classification violation: pii workloads require signed container images")
		}

	case ClassificationFinancial:
		if !spec.MTLSEnabled {
			violations = append(violations,
				"classification violation: financial workloads require mTLS enabled")
		}

		if !spec.ImageSigned {
			violations = append(violations,
				"classification violation: financial workloads require signed container images")
		}

		if spec.MonthlyBudgetCap <= 0 {
			violations = append(violations,
				"classification violation: financial workloads require a positive monthly budget cap")
		}

	default:
		violations = append(violations,
			fmt.Sprintf("unsupported data classification %q", classification))
	}

	// 2. Global EU residency boundary.
	if !slices.Contains(e.allowedEURegions, region) {
		violations = append(violations,
			fmt.Sprintf("region %q is outside approved EU residency boundary", region))
	}

	// 3. Tenant-specific residency restrictions.
	if len(normalizedTenantRegions) > 0 &&
		!slices.Contains(normalizedTenantRegions, region) {

		violations = append(violations,
			fmt.Sprintf("region %q is not permitted for tenant %q",
				region, spec.TenantID))
	}

	// 4. Zero-trust and supply-chain enforcement.
	if e.requireMTLS && !spec.MTLSEnabled {
		violations = append(violations,
			"zero-trust violation: mTLS must be enabled")
	}

	if e.requireSignedImg && !spec.ImageSigned {
		violations = append(violations,
			"supply-chain violation: container image signature is required")
	}

	// 5. FinOps budget enforcement.
	if spec.MonthlyBudgetCap > 0 &&
		spec.EstimatedMonthly > spec.MonthlyBudgetCap {

		violations = append(violations,
			fmt.Sprintf(
				"finops violation: estimated cost %.2f EUR exceeds budget cap %.2f EUR",
				spec.EstimatedMonthly,
				spec.MonthlyBudgetCap,
			))
	}

	if len(violations) > 0 {
		return Decision{
			Allowed:    false,
			Violations: violations,
			Summary: fmt.Sprintf(
				"denied workload %s/%s: %d policy violation(s)",
				spec.TenantID,
				spec.WorkloadID,
				len(violations),
			),
		}, nil
	}

	return Decision{
		Allowed: true,
		Summary: fmt.Sprintf(
			"approved workload %s/%s (%s) in %s",
			spec.TenantID,
			spec.WorkloadID,
			classification,
			region,
		),
	}, nil
}
