package services

// This file re-exports the agency rollup command types from the commands
// sub-package. They live in a separate package to break the import cycle:
//
//	services → aggregators (for result types in result_writer.go)
//	aggregators → commands (for SubmitAgencyRollupCommand + params)
//	commands → (no dependency on services or aggregators)
//
// Callers that import "services" can still use the types as
// services.SubmitAgencyRollupCommand, services.RenterBalancesParams, etc.

import rollupCmds "maagi/internal/modules/reporting/application/commands"

// SubmitAgencyRollupCommand is an alias for commands.SubmitAgencyRollupCommand.
type SubmitAgencyRollupCommand = rollupCmds.SubmitAgencyRollupCommand

// RenterBalancesParams is an alias for commands.RenterBalancesParams.
type RenterBalancesParams = rollupCmds.RenterBalancesParams

// OwnerDisbursementsParams is an alias for commands.OwnerDisbursementsParams.
type OwnerDisbursementsParams = rollupCmds.OwnerDisbursementsParams

// ExpensesByBearerParams is an alias for commands.ExpensesByBearerParams.
type ExpensesByBearerParams = rollupCmds.ExpensesByBearerParams
