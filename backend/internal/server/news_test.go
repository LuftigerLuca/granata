package server_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/live"
	"github.com/LuftigerLuca/granata/backend/internal/news"
	"github.com/LuftigerLuca/granata/backend/internal/server"
)

type fakeNews struct {
	news news.News
	err  error
	user uuid.UUID
}

func (f *fakeNews) List(_ context.Context, user uuid.UUID) (news.News, error) {
	f.user = user
	return f.news, f.err
}

var testNews = news.News{Total: 12, Entries: []news.Entry{{
	Kind: "lineup", ID: lineupID, Title: "Window smoke", Count: 3, Map: "mirage", Owner: "bobby",
	CreatedAt: time.Date(2031, 2, 3, 4, 5, 6, 0, time.UTC),
}}}

func TestListNews(t *testing.T) {
	for name, tc := range map[string]struct {
		news   fakeNews
		auth   fakeAuth
		status int
		answer string
	}{
		"news": {
			news: fakeNews{news: testNews}, status: http.StatusOK,
			answer: `{"items":[{"count":3,"createdAt":"2031-02-03T04:05:06Z","id":"` + lineupID.String() + `","kind":"lineup","map":"mirage","owner":"bobby","title":"Window smoke"}],"total":12}`,
		},
		"nothing new":       {status: http.StatusOK, answer: `{"items":[],"total":0}`},
		"unknown session":   {auth: fakeAuth{authenticateErr: auth.ErrUnauthenticated}, status: http.StatusUnauthorized},
		"the check fails":   {auth: fakeAuth{authenticateErr: errors.New("boom")}, status: http.StatusInternalServerError},
		"the reading fails": {news: fakeNews{err: errors.New("boom")}, status: http.StatusInternalServerError},
	} {
		t.Run(name, func(t *testing.T) {
			h := server.New(fakePinger{}, &tc.auth, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &tc.news, live.NewHub(), server.Options{})
			rec := send(h, http.MethodGet, "/news", "", true)
			if rec.Code != tc.status {
				t.Fatalf("status = %d %s, want %d", rec.Code, rec.Body, tc.status)
			}
			if tc.answer == "" {
				return
			}
			if got := rec.Body.String(); got != tc.answer+"\n" {
				t.Errorf("answer = %s, want %s", got, tc.answer)
			}
			if tc.news.user != testUser.ID {
				t.Errorf("the news are those of %v, want the user of the session", tc.news.user)
			}
		})
	}
}
