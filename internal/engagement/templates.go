package engagement

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type pbcTemplate struct {
	Category string
	Title    string
}

type auditTemplate struct {
	Area      string
	Procedure string
}

// Built-in default templates seeded per firm on first engagement creation.
var defaultPBCTemplates = []pbcTemplate{
	{"General", "Prior year audited financial statements"},
	{"General", "Trial balance / general ledger"},
	{"Cash & Bank", "Bank statements and reconciliations"},
	{"Receivables", "Accounts receivable aging"},
	{"Payables", "Accounts payable listing"},
	{"Inventory", "Inventory listing / count sheets"},
	{"Fixed Assets", "Fixed asset register"},
	{"Legal", "Board / shareholder meeting minutes"},
	{"Legal", "Significant contracts and lease agreements"},
	{"Tax", "Tax returns and assessments"},
}

var defaultAuditProgram = []auditTemplate{
	{"Cash & Bank", "Obtain and review bank confirmations"},
	{"Cash & Bank", "Test bank reconciliations"},
	{"Receivables", "Send accounts receivable confirmations"},
	{"Receivables", "Test subsequent cash receipts"},
	{"Inventory", "Attend physical inventory count"},
	{"Inventory", "Test inventory valuation"},
	{"Payables", "Search for unrecorded liabilities"},
	{"Payables", "Perform payables cutoff testing"},
	{"Revenue", "Test revenue recognition"},
	{"Revenue", "Perform revenue cutoff testing"},
	{"Fixed Assets", "Vouch additions to supporting documents"},
	{"Fixed Assets", "Recompute depreciation"},
}

// seedFirmTemplates inserts the built-in default templates for a firm the first
// time only (when the firm has none). Idempotent, runs inside the create tx.
func seedFirmTemplates(ctx context.Context, tx pgx.Tx, firmID uuid.UUID) error {
	var pbcCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM pbc_templates WHERE firm_id = $1`, firmID).Scan(&pbcCount); err != nil {
		return err
	}
	if pbcCount == 0 {
		for i, t := range defaultPBCTemplates {
			if _, err := tx.Exec(ctx,
				`INSERT INTO pbc_templates (firm_id, category, title, sort_order) VALUES ($1, $2, $3, $4)`,
				firmID, t.Category, t.Title, i,
			); err != nil {
				return err
			}
		}
	}

	var apCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM audit_program_templates WHERE firm_id = $1`, firmID).Scan(&apCount); err != nil {
		return err
	}
	if apCount == 0 {
		for i, t := range defaultAuditProgram {
			if _, err := tx.Exec(ctx,
				`INSERT INTO audit_program_templates (firm_id, audit_area, procedure, sort_order) VALUES ($1, $2, $3, $4)`,
				firmID, t.Area, t.Procedure, i,
			); err != nil {
				return err
			}
		}
	}
	return nil
}
