package main

import (
	"context"
	"fmt"
	"slices"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// freeShipping is the total, in cents, that ships for free.
const freeShipping = 5000

// steps is the number of steps in the guide.
const steps = 13

// product is an entry of the catalog, priced in cents.
type product struct {
	Name    string
	Price   int
	Options []string
}

// line is a product in the cart.
type line struct {
	Name    string
	Price   int
	Qty     int
	Gift    bool
	Open    bool
	Options []string
}

// shop is the state of the shop page.
type shop struct {
	SignedIn bool
	Member   bool
	Cart     []line
	Catalog  []product
	Payment  string
	Step     int
}

// mountShop starts a guest with an empty cart.
func mountShop(live.Ctx) (*shop, error) { return newShop(), nil }

// newShop returns a guest's shop with an empty cart and three products.
func newShop() *shop {
	return &shop{Step: 1, Catalog: []product{
		{Name: "Coffee", Price: 1200, Options: []string{"whole beans", "250 g"}},
		{Name: "Mug", Price: 900, Options: []string{"white", "350 ml"}},
		{Name: "Grinder", Price: 4500, Options: []string{"hand-cranked", "steel burrs"}},
	}}
}

// SignIn marks the shopper as signed in.
func (s *shop) SignIn(lv live.Ctx) { s.SignedIn = true }

// SignOut marks the shopper as signed out, without membership.
func (s *shop) SignOut(lv live.Ctx) { s.SignedIn, s.Member = false, false }

// Join makes a signed-in shopper a member.
func (s *shop) Join(lv live.Ctx) { s.Member = s.SignedIn }

// Leave ends the membership.
func (s *shop) Leave(lv live.Ctx) { s.Member = false }

// PayByCard picks the card as the payment method.
func (s *shop) PayByCard(lv live.Ctx) { s.Payment = "card" }

// PayByInvoice picks the invoice as the payment method.
func (s *shop) PayByInvoice(lv live.Ctx) { s.Payment = "invoice" }

// Next moves the guide to its next step.
func (s *shop) Next(lv live.Ctx) { s.Step = min(s.Step+1, steps) }

// Back moves the guide to its previous step.
func (s *shop) Back(lv live.Ctx) { s.Step = max(s.Step-1, 1) }

// Reset returns to a guest with an empty cart, at the guide's first step.
func (s *shop) Reset(lv live.Ctx) { *s = *newShop() }

// Add puts a product in the cart, or adds one to its line.
func (s *shop) Add(lv live.Ctx, name string) {
	if i := s.find(name); i >= 0 {
		s.Cart[i].Qty++
		return
	}
	for _, p := range s.Catalog {
		if p.Name == name {
			s.Cart = append(s.Cart, line{Name: p.Name, Price: p.Price, Qty: 1, Options: p.Options})
		}
	}
}

// More adds one to a line.
func (s *shop) More(lv live.Ctx, name string) {
	if i := s.find(name); i >= 0 {
		s.Cart[i].Qty++
	}
}

// Less takes one from a line, and removes the line at zero.
func (s *shop) Less(lv live.Ctx, name string) {
	i := s.find(name)
	if i < 0 {
		return
	}
	s.Cart[i].Qty--
	if s.Cart[i].Qty == 0 {
		s.Cart = slices.Delete(s.Cart, i, i+1)
	}
}

// Wrap toggles a line's gift wrap.
func (s *shop) Wrap(lv live.Ctx, name string) {
	if i := s.find(name); i >= 0 {
		s.Cart[i].Gift = !s.Cart[i].Gift
	}
}

// Details opens or closes a line's list of options.
func (s *shop) Details(lv live.Ctx, name string) {
	if i := s.find(name); i >= 0 {
		s.Cart[i].Open = !s.Cart[i].Open
	}
}

// inCart reports whether the cart holds a line for the product.
func (s *shop) inCart(name string) bool { return s.find(name) >= 0 }

// total sums the lines: members pay 10% less and wrap gifts for free.
func (s *shop) total() int {
	total := 0
	for _, l := range s.Cart {
		sub := l.Price * l.Qty
		if s.Member {
			sub = memberPrice(sub)
		} else if l.Gift {
			sub += 200
		}
		total += sub
	}
	return total
}

// find returns the index of the product's line, or -1.
func (s *shop) find(name string) int {
	return slices.IndexFunc(s.Cart, func(l line) bool { return l.Name == name })
}

// memberPrice applies the member discount of 10%.
func memberPrice(cents int) int { return cents * 9 / 10 }

// money formats cents as dollars.
func money(cents int) string { return fmt.Sprintf("$%d.%02d", cents/100, cents%100) }

func shopComponent(lv live.Ctx, s *shop) live.Component {
	return component.Must(component.New(
		func(context.Context) (*tree.Tree, error) { return shopPageTree(lv, s) },
	))
}
