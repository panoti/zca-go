package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"

	"github.com/panoti/zca-go/errs"
	"github.com/panoti/zca-go/internal/session"
)

var logoutPattern = regexp.MustCompile(`listSetSidUrls\s*:\s*(\[[^\]]*\])`)

// Logout ends the session at Zalo and stops Listen, which then returns errs.ErrLoggedOut. The credentials can't be used
// any more.
func (c *Client) Logout(ctx context.Context) error {
	answer, err := c.s.Do(ctx, session.Request{
		Method: http.MethodPost, URL: "https://id.zalo.me/jr/logout-token", Form: map[string]string{"continue": webReferer},
	})
	if err != nil {
		return err
	}
	if err := answer.Check(); err != nil {
		return err
	}
	var reply struct {
		session.Reply
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := answer.Decode(&reply); err != nil {
		return err
	}
	if err := reply.Err(); err != nil {
		return err
	}
	if reply.Data.Token == "" {
		return errors.New("zalo: got no token to log out with")
	}
	page, err := c.s.Do(ctx, session.Request{
		Method: http.MethodPost, URL: accountURL + "/logout", Form: map[string]string{"token": reply.Data.Token},
	})
	if err != nil {
		return err
	}
	if err := page.Check(); err != nil {
		return err
	}
	// The page opens one address on each of Zalo's hosts, and each of them takes its cookies back.
	var addresses []string
	match := logoutPattern.FindSubmatch(page.Body)
	if match == nil || json.Unmarshal(match[1], &addresses) != nil {
		return errors.New("zalo: the logout page has no addresses, Zalo may have changed it")
	}
	for _, address := range addresses {
		if _, err := c.s.Do(ctx, session.Request{URL: address, Header: map[string]string{"Referer": "https://id.zalo.me/"}}); err != nil {
			return err
		}
	}
	c.stopListening(errs.ErrLoggedOut)
	return nil
}
