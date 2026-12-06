package main

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/log"
	"github.com/machinebox/graphql"
)

var (
	client             *graphql.Client
	ctx                context.Context
	user_info_response *Response
	authSet            bool
)

func TestMain(m *testing.M) {

	client = graphql.NewClient(apiURL)
	ctx = context.Background()
	rawToken := os.Getenv("HARDCOVER_API_TOKEN")
	if rawToken == "" {
		log.Info("api token not set")
		authSet = false
	} else {
		authToken = strings.TrimSpace(rawToken)
		if !strings.HasPrefix(authToken, "Bearer ") {
			authToken = "Bearer " + authToken
		}
		var err error
		authSet = true
		user_info_response, err = queryUserInfo(ctx, *client)
		if err != nil {
			log.Fatal("failed to parse api", err)
		}

	}

	returnCode := m.Run()
	os.Exit(returnCode)
}

func TestVerifyUser(t *testing.T) {
	if authSet == false {
		t.Log("SKIPPING TEST - Auth token not set")
		t.Skip()
	}
	if len(user_info_response.Me) == 0 {
		log.Debug("", user_info_response.Me)
		t.Logf("User: %s", user_info_response.Me[0].Username)
		t.Fatal("unable to find username")
	}

	t.Logf("User: %s", user_info_response.Me[0].Username)

}

func TestFormatLocation(t *testing.T) {
	str := func(s string) *string { return &s }
	num := func(f float64) *float64 { return &f }

	cases := []struct {
		name string
		pos  *Position
		want string
	}{
		{"nil", nil, ""},
		{"empty", &Position{}, ""},
		{"pages", &Position{Type: str("pages"), Value: num(11), Percent: num(2), Possible: num(464)}, "p. 11 of 464"},
		{"pages no total", &Position{Type: str("pages"), Value: num(11)}, "p. 11"},
		{"percent only", &Position{Percent: num(25.6), Possible: num(96)}, "26%"},
	}
	for _, c := range cases {
		if got := formatLocation(c.pos); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
