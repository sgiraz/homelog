package handlers

import (
	"net/http"
	"testing"
	"time"

	"github.com/sgiraz/homelog/internal/models"
)

// breakPayer points the service's payer at a member of another household, so
// creating the expense of any of its bills fails.
func (f *moneyFixture) breakPayer(t *testing.T, util *models.Utility) {
	t.Helper()
	other := models.Household{Name: "Elsewhere"}
	mustCreate(t, f.db, &other)
	stranger := models.HouseholdMember{HouseholdID: other.ID, Name: "Stranger", Role: "member", IsVirtual: true}
	mustCreate(t, f.db, &stranger)
	if err := f.db.Model(&models.Utility{}).Where("id = ?", util.ID).Update("paid_by_member_id", stranger.ID).Error; err != nil {
		t.Fatalf("break payer: %v", err)
	}
}

// assertNotPaid checks that the bill, its installments and its expenses show
// no payment.
func (f *moneyFixture) assertNotPaid(t *testing.T, billID uint) {
	t.Helper()
	var bill models.Bill
	if err := f.db.First(&bill, billID).Error; err != nil {
		t.Fatalf("load bill %d: %v", billID, err)
	}
	if bill.IsPaid {
		t.Errorf("bill %d is paid, want unpaid", billID)
	}
	if n := countRows(t, f, &models.BillInstallment{}, "bill_id = ? AND is_paid = ?", billID, true); n != 0 {
		t.Errorf("bill %d has %d paid installment(s), want none", billID, n)
	}
	if n := countRows(t, f, &models.Expense{}, "bill_id = ?", billID); n != 0 {
		t.Errorf("bill %d has %d expense(s), want none", billID, n)
	}
}

func countRows(t *testing.T, f *moneyFixture, model any, query string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := f.db.Model(model).Where(query, args...).Count(&n).Error; err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

// A bill must never show as paid while its expense is missing: that payment
// would be in no expense list and no balance. Every path that marks a bill or
// an installment paid either creates the expense or leaves it unpaid and says so.
func TestBillPaid_ExpenseFailure_LeavesItUnpaid(t *testing.T) {
	f := setupMoneyFixture(t)

	util, bill, _ := f.seedBill(t, "", "", false, 80)
	inst := models.BillInstallment{BillID: bill.ID, Number: 1, DueDate: bill.DueDate, Amount: 80}
	mustCreate(t, f.db, &inst)
	f.breakPayer(t, &util)
	base := "/utilities/" + itoa(util.ID) + "/bills/"

	t.Run("toggle", func(t *testing.T) {
		rec := doJSON(t, f.router, http.MethodPut, base+itoa(bill.ID), f.aliceTok, map[string]any{"is_paid": true})
		if rec.Code != http.StatusInternalServerError || errorCode(t, rec) != "server_error" {
			t.Fatalf("status %d, body %s; want 500 server_error", rec.Code, rec.Body.String())
		}
		f.assertNotPaid(t, bill.ID)
	})

	t.Run("full update", func(t *testing.T) {
		rec := doJSON(t, f.router, http.MethodPut, base+itoa(bill.ID)+"/full", f.aliceTok, map[string]any{
			"bill_number": "B-EDITED", "issue_date": bill.IssueDate, "period_start": bill.PeriodStart,
			"period_end": bill.PeriodEnd, "due_date": bill.DueDate, "amount_total": 80, "is_paid": true,
		})
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status %d, body %s; want 500", rec.Code, rec.Body.String())
		}
		f.assertNotPaid(t, bill.ID)
		var fresh models.Bill
		f.db.First(&fresh, bill.ID)
		if fresh.BillNumber != "B-001" {
			t.Errorf("bill number = %q: the edits must roll back with the payment", fresh.BillNumber)
		}
	})

	t.Run("new bill", func(t *testing.T) {
		now := time.Now()
		rec := doJSON(t, f.router, http.MethodPost, "/utilities/"+itoa(util.ID)+"/bills", f.aliceTok, map[string]any{
			"bill_number": "B-002", "issue_date": now, "period_start": now.AddDate(0, -1, 0),
			"period_end": now, "due_date": now, "amount_total": 80, "is_paid": true,
		})
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status %d, body %s; want 500", rec.Code, rec.Body.String())
		}
		if n := countRows(t, f, &models.Bill{}, "utility_id = ?", util.ID); n != 1 {
			t.Errorf("utility has %d bills, want only the seeded one", n)
		}
		if n := countRows(t, f, &models.BillInstallment{}, "bill_id <> ?", bill.ID); n != 0 {
			t.Errorf("%d installment(s) left from the refused bill", n)
		}
	})

	t.Run("installment", func(t *testing.T) {
		util2, bill2, _ := f.seedBill(t, "", "", true, 100)
		f.breakPayer(t, &util2)
		first := models.BillInstallment{BillID: bill2.ID, Number: 1, DueDate: bill2.DueDate, Amount: 50}
		second := models.BillInstallment{BillID: bill2.ID, Number: 2, DueDate: bill2.DueDate.AddDate(0, 1, 0), Amount: 50}
		mustCreate(t, f.db, &first, &second)

		path := "/utilities/" + itoa(util2.ID) + "/bills/" + itoa(bill2.ID) + "/installments/" + itoa(first.ID)
		rec := doJSON(t, f.router, http.MethodPatch, path, f.aliceTok, map[string]any{"is_paid": true})
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status %d, body %s; want 500", rec.Code, rec.Body.String())
		}
		f.assertNotPaid(t, bill2.ID)
	})
}

// The sweep leaves an installment whose expense fails unpaid, so it pays it on
// a later pass once the cause is gone.
func TestDomiciliationSweep_RetriesAfterExpenseFailure(t *testing.T) {
	f := setupMoneyFixture(t)

	util, bill, _ := f.seedBill(t, "", "", false, 30)
	if err := f.db.Model(&models.Utility{}).Where("id = ?", util.ID).Update("is_domiciled", true).Error; err != nil {
		t.Fatalf("set domiciled: %v", err)
	}
	inst := models.BillInstallment{BillID: bill.ID, Number: 1, DueDate: time.Now().AddDate(0, 0, -2), Amount: 30}
	mustCreate(t, f.db, &inst)
	f.breakPayer(t, &util)

	h := NewUtilityHandler(f.db)
	h.RunDomiciliationSweep()
	f.assertNotPaid(t, bill.ID)

	if err := f.db.Model(&models.Utility{}).Where("id = ?", util.ID).Update("paid_by_member_id", f.mAlice.ID).Error; err != nil {
		t.Fatalf("restore payer: %v", err)
	}
	h.RunDomiciliationSweep()

	var fresh models.BillInstallment
	f.db.First(&fresh, inst.ID)
	if !fresh.IsPaid || fresh.ExpenseID == nil {
		t.Fatalf("installment after retry: is_paid=%v expense_id=%v, want paid with its expense", fresh.IsPaid, fresh.ExpenseID)
	}
	if n := countRows(t, f, &models.Expense{}, "bill_installment_id = ?", inst.ID); n != 1 {
		t.Errorf("installment has %d expense(s), want 1", n)
	}
}
