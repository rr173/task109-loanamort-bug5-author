package loan_test

import (
	"context"
	"errors"
	"testing"

	"task109-loanamort/internal/loan"
	"task109-loanamort/internal/store"
)

func TestFullPrepaymentClosesLoanAndBlocksFurtherMutation(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(t.TempDir() + "/loan.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := loan.New(db)
	b, err := svc.CreateBorrower(ctx, loan.CreateBorrowerRequest{Name: "borrower"})
	if err != nil {
		t.Fatal(err)
	}
	l, err := svc.CreateLoan(ctx, loan.CreateLoanRequest{BorrowerID: b.BorrowerID, PrincipalCents: 100000, AnnualPercent: 12, Periods: 4, Type: loan.EqualInstallment})
	if err != nil {
		t.Fatal(err)
	}
	_, got, err := svc.Prepay(ctx, l.LoanID, loan.PrepayRequest{AmountCents: l.Principal, Strategy: loan.ReduceTerm})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != loan.StatusClosed {
		t.Fatalf("status=%s, want %s", got.Status, loan.StatusClosed)
	}
	if _, _, err = svc.RecordPayment(ctx, l.LoanID, loan.RecordPaymentRequest{AmountCents: 1}); !errors.Is(err, loan.ErrTerminal) {
		t.Fatalf("record after close error=%v, want terminal", err)
	}
}
