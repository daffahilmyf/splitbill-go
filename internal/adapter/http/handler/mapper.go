package handler

import (
	"time"

	"github.com/daffahilmyf/split-bill-go/internal/app"
	"github.com/daffahilmyf/split-bill-go/internal/domain"
)

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func formatTimePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func toMoneyResponse(m domain.Money) MoneyResponse {
	return MoneyResponse{AmountCents: m.Amount, Currency: m.Currency}
}

func toGroupResponse(g domain.Group) GroupResponse {
	return GroupResponse{
		ID:        g.ID,
		Name:      g.Name,
		OwnerID:   g.OwnerID,
		CreatedAt: formatTime(g.CreatedAt),
	}
}

func toMembershipResponse(m domain.Membership) MembershipResponse {
	return MembershipResponse{
		ID:        m.ID,
		GroupID:   m.GroupID,
		UserID:    m.UserID,
		Role:      m.Role,
		CreatedAt: formatTime(m.CreatedAt),
	}
}

func toInviteResponse(i domain.Invite) InviteResponse {
	return InviteResponse{
		ID:         i.ID,
		GroupID:    i.GroupID,
		Email:      i.Email,
		Token:      i.Token,
		Status:     string(i.Status),
		ExpiresAt:  formatTime(i.ExpiresAt),
		CreatedAt:  formatTime(i.CreatedAt),
		AcceptedAt: formatTimePtr(i.AcceptedAt),
	}
}

func toSplitResponse(s domain.Split) SplitResponse {
	return SplitResponse{
		ID:        s.ID,
		ExpenseID: s.ExpenseID,
		UserID:    s.UserID,
		Amount:    toMoneyResponse(s.Amount),
	}
}

func toExpenseResponse(e domain.Expense) ExpenseResponse {
	splits := make([]SplitResponse, 0, len(e.Splits))
	for _, s := range e.Splits {
		splits = append(splits, toSplitResponse(s))
	}

	return ExpenseResponse{
		ID:          e.ID,
		GroupID:     e.GroupID,
		PaidByUser:  e.PaidByUser,
		Amount:      toMoneyResponse(e.Amount),
		Description: e.Description,
		IncurredAt:  formatTime(e.IncurredAt),
		CreatedAt:   formatTime(e.CreatedAt),
		Splits:      splits,
	}
}

func toPaymentResponse(p domain.Payment) PaymentResponse {
	return PaymentResponse{
		ID:        p.ID,
		GroupID:   p.GroupID,
		PayerID:   p.PayerID,
		PayeeID:   p.PayeeID,
		Amount:    toMoneyResponse(p.Amount),
		PaidAt:    formatTime(p.PaidAt),
		CreatedAt: formatTime(p.CreatedAt),
	}
}

func toBalanceResponse(b app.Balance) BalanceResponse {
	return BalanceResponse{
		UserID: b.UserID,
		Amount: toMoneyResponse(b.Amount),
	}
}

func toScanResponse(s domain.Scan) ScanResponse {
	return ScanResponse{
		ID:          s.ID,
		UserID:      s.UserID,
		FileKey:     s.FileKey,
		Status:      string(s.Status),
		WebhookURL:  s.WebhookURL,
		ErrorReason: s.ErrorReason,
		CreatedAt:   formatTime(s.CreatedAt),
		UpdatedAt:   formatTime(s.UpdatedAt),
	}
}

func toScanResultResponse(r *domain.ScanResult) *ScanResultResponse {
	if r == nil {
		return nil
	}
	return &ScanResultResponse{
		ScanID:     r.ScanID,
		Merchant:   r.Merchant,
		Date:       formatTimePtr(r.Date),
		Subtotal:   toMoneyResponse(r.Subtotal),
		Tax:        toMoneyResponse(r.Tax),
		Tip:        toMoneyResponse(r.Tip),
		Total:      toMoneyResponse(r.Total),
		Confidence: r.Confidence,
		ParsedAt:   formatTime(r.ParsedAt),
	}
}

func toScanItemResponses(items []domain.ScanItem) []ScanItemResponse {
	res := make([]ScanItemResponse, 0, len(items))
	for _, item := range items {
		res = append(res, ScanItemResponse{
			ScanID:     item.ScanID,
			Name:       item.Name,
			Quantity:   item.Quantity,
			Amount:     toMoneyResponse(item.Amount),
			LineNo:     item.LineNo,
			Confidence: item.Confidence,
		})
	}
	return res
}
