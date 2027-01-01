package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/harkandavez/split-bill-go/internal/helper/money"
	"github.com/harkandavez/split-bill-go/internal/model"
	"github.com/harkandavez/split-bill-go/internal/model/dto"
	"github.com/harkandavez/split-bill-go/internal/model/entity"
	"github.com/harkandavez/split-bill-go/internal/repository"
	"gorm.io/gorm"
)

type paymentServiceImpl struct {
	repo            repository.PaymentRepository
	repoBill        repository.BillRepository
	repoParticipant repository.ParticipantRepository
	repoExpense     repository.ExpenseRepository
	db              *gorm.DB
}

func NewPaymentService(
	repo repository.PaymentRepository,
	repoBill repository.BillRepository,
	repoParticipant repository.ParticipantRepository,
	repoExpense repository.ExpenseRepository,
	db *gorm.DB,
) PaymentService {
	return &paymentServiceImpl{
		repo:            repo,
		repoBill:        repoBill,
		repoParticipant: repoParticipant,
		repoExpense:     repoExpense,
		db:              db,
	}
}

// ProcessPayment implements [PaymentService].
func (p *paymentServiceImpl) ProcessPayment(publicID string, req dto.PaymentRq) error {
	bill, err := p.repoBill.GetBillByPublicID(publicID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.NewNotFound("Split bill not found")
		}
		return model.NewInternalError("Database error")
	}

	access, err := LoadBillAccess(p.db, bill)
	if err != nil {
		return err
	}
	if access.ReadOnly {
		return access.ReadOnlyError()
	}

	var exists bool
	exists, err = p.repoParticipant.ExistsByIDAndBillID(req.ParticipantID, bill.ID)
	if err != nil {
		return model.NewInternalError("Database error")
	}
	if !exists {
		return model.NewBadRequest("participant_id is not a participant of this bill")
	}

	expense, err := p.repoExpense.FindExpenseByID(p.db, req.ExpenseID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.NewNotFound("Expense not found")
		}
		return model.NewInternalError("Database error")
	}
	if expense.BillID != bill.ID {
		return model.NewNotFound("Expense not found in this bill")
	}

	amount, err := money.FromString(req.Amount, bill.Currency)
	if err != nil {
		return model.NewBadRequest(fmt.Sprintf("invalid amount format: %v", err))
	}
	if !amount.IsPositive() {
		return model.NewBadRequest("amount must be greater than zero")
	}
	// Satu expense dibayar penuh oleh satu payer; nominal wajib sama
	// dengan total expense supaya tidak ada uang yang hilang dari hitungan.
	if amount.Amount != expense.Amount {
		return model.NewBadRequest("nominal pembayaran harus sama dengan total pengeluaran")
	}

	payment := entity.Payment{
		BillID:    bill.ID,
		ExpenseID: req.ExpenseID,
		PaidBy:    req.ParticipantID,
		Amount:    amount.Amount,
		PaidAt:    time.Now(),
	}

	// Pindah payer: hapus payment lama + upsert yang baru atomik.
	// Tanpa old_participant_id (atau sama dengan yang baru) = upsert biasa.
	if req.OldParticipantID != nil && *req.OldParticipantID != req.ParticipantID {
		oldExists, err := p.repoParticipant.ExistsByIDAndBillID(*req.OldParticipantID, bill.ID)
		if err != nil {
			return model.NewInternalError("Database error")
		}
		if !oldExists {
			return model.NewBadRequest("old_participant_id is not a participant of this bill")
		}

		if err := p.repo.MovePaymentTransaction(bill.ID, req.ExpenseID, *req.OldParticipantID, payment); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return model.NewNotFound("old payment not found")
			}
			return model.NewInternalError("Database error")
		}
		return nil
	}

	return p.repo.SavePaymentTransaction(payment)
}

// ReplaceExpensePayments mengganti seluruh payer satu expense.
// payments kosong = hapus semua payer (expense belum/tidak dibayar).
func (p *paymentServiceImpl) ReplaceExpensePayments(
	publicID string,
	req dto.ReplacePaymentsRq,
) error {
	bill, err := p.repoBill.GetBillByPublicID(publicID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.NewNotFound("Bill not found")
		}
		return model.NewInternalError("Database error")
	}

	access, err := LoadBillAccess(p.db, bill)
	if err != nil {
		return err
	}
	if access.ReadOnly {
		return access.ReadOnlyError()
	}

	expense, err := p.repoExpense.FindExpenseByID(p.db, req.ExpenseID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.NewNotFound("Expense not found")
		}
		return model.NewInternalError("Database error")
	}
	if expense.BillID != bill.ID {
		return model.NewNotFound("Expense not found in this bill")
	}

	seen := make(map[int64]bool, len(req.Payments))
	payments := make([]entity.Payment, 0, len(req.Payments))
	for _, item := range req.Payments {
		if item.ParticipantID <= 0 {
			return model.NewBadRequest("participant_id invalid")
		}
		if seen[item.ParticipantID] {
			return model.NewBadRequest("participant pembayar duplikat")
		}
		seen[item.ParticipantID] = true

		exists, err := p.repoParticipant.ExistsByIDAndBillID(item.ParticipantID, bill.ID)
		if err != nil {
			return model.NewInternalError("Database error")
		}
		if !exists {
			return model.NewBadRequest("participant_id bukan peserta bill ini")
		}

		amount, err := money.FromString(item.Amount, bill.Currency)
		if err != nil {
			return model.NewBadRequest("invalid amount format")
		}
		if !amount.IsPositive() {
			return model.NewBadRequest("amount must be greater than zero")
		}

		payments = append(payments, entity.Payment{
			BillID:    bill.ID,
			ExpenseID: req.ExpenseID,
			PaidBy:    item.ParticipantID,
			Amount:    amount.Amount,
			PaidAt:    time.Now(),
		})
	}

	// Total seluruh pembayar wajib menutup penuh expense.
	var total int64
	for _, pay := range payments {
		total += pay.Amount
	}
	if total != expense.Amount {
		return model.NewBadRequest("total pembayaran harus sama dengan total pengeluaran")
	}

	if err := p.repo.ReplaceExpensePayments(bill.ID, req.ExpenseID, payments); err != nil {
		return model.NewInternalError("gagal menyimpan pembayar")
	}
	return nil
}
