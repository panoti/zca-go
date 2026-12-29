package api

import (
	"cmp"
	"context"
	"strconv"
	"strings"

	"github.com/panoti/zca-go/model"
)

// BankAccountOptions describe a bank account.
type BankAccountOptions struct {
	Bank   model.BinBankCard
	Number string
	// Holder is the name of its owner. It is sent in capital letters without accents.
	Holder string
}

func (c *Client) bankAccount(options BankAccountOptions) map[string]any {
	params := map[string]any{"bin": options.Bank, "bank_number": options.Number, "language": c.s.Language}
	if name := normalizeHolderName(options.Holder); name != "" {
		params["holder_name"] = name
	}
	return params
}

// CreateBankAccount saves one of our bank accounts. Zalo answers with error -263 if it is saved already, and 810 if
// something in it is wrong.
func (c *Client) CreateBankAccount(ctx context.Context, options BankAccountOptions) (model.BankAccount, error) {
	return invoke[model.BankAccount](ctx, c, call{
		service: "zimsg", path: "/api/transfer/create", post: true, params: c.bankAccount(options),
	})
}

// UpdateBankAccount changes a saved bank account. All of options is written.
func (c *Client) UpdateBankAccount(ctx context.Context, accountID int, options BankAccountOptions) (model.BankAccount, error) {
	params := c.bankAccount(options)
	params["account_id"] = accountID
	return invoke[model.BankAccount](ctx, c, call{service: "zimsg", path: "/api/transfer/update", post: true, params: params})
}

// BankAccountList is one page of our saved bank accounts.
type BankAccountList struct {
	HasMore model.Int           `json:"hasMore"`
	Total   model.Int           `json:"total"`
	MyBanks []model.BankAccount `json:"myBanks"`
}

// DeleteBankAccount deletes a saved bank account and returns the others. Zalo answers with error -265 if it is gone
// already, and 810 if it is the default one.
func (c *Client) DeleteBankAccount(ctx context.Context, accountID int, isDefault bool) (BankAccountList, error) {
	return invoke[BankAccountList](ctx, c, call{service: "zimsg", path: "/api/transfer/delete", post: true, params: map[string]any{
		"account_id": accountID, "is_default": isDefault, "language": c.s.Language,
	}})
}

// GetListBankAccount returns our saved bank accounts. The first page is 0, limit 0 means 20.
func (c *Client) GetListBankAccount(ctx context.Context, page, limit int) (BankAccountList, error) {
	return invoke[BankAccountList](ctx, c, call{service: "zimsg", path: "/api/transfer/list", params: map[string]any{
		"page": page, "limit": cmp.Or(limit, 20),
	}})
}

// GetListBank returns the banks that Zalo knows.
func (c *Client) GetListBank(ctx context.Context) ([]model.BankInfo, error) {
	answer, err := invoke[struct {
		Banks []model.BankInfo `json:"banks"`
	}](ctx, c, call{service: "zimsg", path: "/api/transfer/conf", params: map[string]any{}})
	return answer.Banks, err
}

// SendBankCard sends a card with a bank account to a chat.
func (c *Client) SendBankCard(ctx context.Context, options BankAccountOptions, threadID model.ID, threadType model.ThreadType) error {
	now := c.s.NewClientID()
	return c.do(ctx, call{service: "zimsg", path: "/api/transfer/card", post: true, params: map[string]any{
		"binBank":     options.Bank,
		"numAccBank":  options.Number,
		"nameAccBank": cmp.Or(strings.ToUpper(options.Holder), "---"),
		"cliMsgId":    strconv.FormatInt(now, 10),
		"tsMsg":       now,
		"destUid":     threadID,
		"destType":    oneIf(threadType == model.ThreadGroup),
	}})
}

// plainLetters are the letters that lose their accents.
var plainLetters = func() map[rune]rune {
	letters := map[rune]rune{}
	for _, group := range []string{
		"AÀÁẢÃẠĂẰẮẲẴẶÂẦẤẨẪẬÄÅ", "DĐ", "EÈÉẺẼẸÊỀẾỂỄỆË", "IÌÍỈĨỊÎÏ", "OÒÓỎÕỌÔỒỐỔỖỘƠỜỚỞỠỢÖ", "UÙÚỦŨỤƯỪỨỬỮỰÛÜ", "YỲÝỶỸỴŸ", "CÇ", "NÑ",
	} {
		list := []rune(group)
		for _, letter := range list {
			letters[letter] = list[0]
		}
	}
	return letters
}()

// normalizeHolderName writes a name as banks do. A name with fewer than 5 letters is refused by Zalo, so it becomes empty.
func normalizeHolderName(name string) string {
	name = strings.Map(func(letter rune) rune {
		if letter >= 0x300 && letter <= 0x36f { // an accent on its own
			return -1
		}
		if plain, ok := plainLetters[letter]; ok {
			return plain
		}
		if letter >= 'A' && letter <= 'Z' || letter >= '0' && letter <= '9' {
			return letter
		}
		return ' '
	}, strings.ToUpper(name))
	name = strings.Join(strings.Fields(name), " ")
	if len(name) < 5 {
		return ""
	}
	return name
}
