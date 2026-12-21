// Package spec_test runs the lookup scenarios. It is a separate module so godog stays out of the library.
package spec_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"testing"

	countrycodes "github.com/0xste/go-country-codes"
	"github.com/cucumber/godog"
)

type scenario struct {
	client  *countrycodes.Client
	country countrycodes.CountryCode
	found   bool
	matches []string
}

func (s *scenario) lookUp(key, value string) error {
	switch key {
	case "alpha-2":
		s.country, s.found = s.client.GetByAlpha2(value)
	case "alpha-3":
		s.country, s.found = s.client.GetByAlpha3(value)
	case "name":
		s.country, s.found = s.client.GetByName(value)
	case "numeric":
		numeric, err := strconv.Atoi(value)
		if err != nil {
			return err
		}
		s.country, s.found = s.client.GetByNumeric(numeric)
	default:
		return fmt.Errorf("unknown key %q", key)
	}
	return nil
}

func (s *scenario) countryIs(want string) error {
	if !s.found || s.country.Name != want {
		return fmt.Errorf("country = %q (found %t), want %q", s.country.Name, s.found, want)
	}
	return nil
}

func (s *scenario) nothingFound() error {
	if s.found {
		return errors.New("found " + s.country.Name + ", want nothing")
	}
	return nil
}

func (s *scenario) search(prefix string) {
	s.matches = nil
	for _, c := range s.client.FindByName(prefix) {
		s.matches = append(s.matches, c.Name)
	}
}

func (s *scenario) matchesAre(table *godog.Table) error {
	var want []string
	for _, row := range table.Rows {
		want = append(want, row.Cells[0].Value)
	}
	slices.Sort(s.matches)
	if !slices.Equal(s.matches, want) {
		return fmt.Errorf("matches = %q, want %q", s.matches, want)
	}
	return nil
}

func TestFeatures(t *testing.T) {
	client, err := countrycodes.NewClient()
	if err != nil {
		t.Fatal(err)
	}
	suite := godog.TestSuite{
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			s := &scenario{}
			sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
				*s = scenario{client: client}
				return ctx, nil
			})
			sc.When(`^I look up the (\S+) "([^"]*)"$`, s.lookUp)
			sc.When(`^I search for names starting "([^"]*)"$`, s.search)
			sc.Then(`^the country is "([^"]*)"$`, s.countryIs)
			sc.Then(`^no country is found$`, s.nothingFound)
			sc.Then(`^the matches are:$`, s.matchesAre)
		},
		Options: &godog.Options{Format: "pretty", Paths: []string{"features"}, Strict: true, TestingT: t},
	}
	if suite.Run() != 0 {
		t.Fatal("feature tests failed")
	}
}
