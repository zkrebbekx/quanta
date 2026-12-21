package quanta

import (
	"errors"
	"math"
	"math/big"
	"testing"
)

func TestSIRegistryContents(t *testing.T) {
	t.Run("Given the registry returned by SI", func(t *testing.T) {
		t.Run("When the promised units are looked for", func(t *testing.T) {
			t.Run("Then every one of them is present with the right dimension", func(t *testing.T) {
				tests := []struct {
					symbol string
					dim    Dimension
				}{
					{"m", Length},
					{"kg", Mass},
					{"s", Time},
					{"A", Current},
					{"K", Temperature},
					{"mol", Amount},
					{"cd", LuminousIntensity},
					{"N", Mass.Mul(Length).Div(Time.Pow(2))},
					{"J", Mass.Mul(Length.Pow(2)).Div(Time.Pow(2))},
					{"W", Mass.Mul(Length.Pow(2)).Div(Time.Pow(3))},
					{"Pa", Mass.Div(Length).Div(Time.Pow(2))},
					{"Hz", Time.Pow(-1)},
					{"C", Current.Mul(Time)},
					{"V", Mass.Mul(Length.Pow(2)).Div(Time.Pow(3)).Div(Current)},
					{"Ω", Mass.Mul(Length.Pow(2)).Div(Time.Pow(3)).Div(Current.Pow(2))},
					{"F", Current.Pow(2).Mul(Time.Pow(4)).Div(Mass).Div(Length.Pow(2))},
					{"L", Length.Pow(3)},
					{"min", Time},
					{"h", Time},
					{"d", Time},
					{"°C", Temperature},
					{"°F", Temperature},
					{"in", Length},
					{"ft", Length},
					{"yd", Length},
					{"mi", Length},
					{"nmi", Length},
					{"g", Mass},
					{"t", Mass},
					{"lb", Mass},
					{"oz", Mass},
					{"st", Mass},
					{"gal_US", Length.Pow(3)},
					{"gal_UK", Length.Pow(3)},
					{"bar", Mass.Div(Length).Div(Time.Pow(2))},
					{"atm", Mass.Div(Length).Div(Time.Pow(2))},
					{"cal", Mass.Mul(Length.Pow(2)).Div(Time.Pow(2))},
					{"Wh", Mass.Mul(Length.Pow(2)).Div(Time.Pow(2))},
					{"eV", Mass.Mul(Length.Pow(2)).Div(Time.Pow(2))},
					{"B", Dimensionless},
					{"bit", Dimensionless},
					{"Δ°C", Temperature},
					{"Δ°F", Temperature},
				}
				for _, tc := range tests {
					t.Run(tc.symbol, func(t *testing.T) {
						got, ok := SI().Unit(tc.symbol)
						if !ok {
							t.Fatalf("%q is not registered", tc.symbol)
						}
						if got.Dimension() != tc.dim {
							t.Errorf("dimension = %v, want %v", got.Dimension(), tc.dim)
						}
						if got.Name() == "" {
							t.Errorf("%q has no name", tc.symbol)
						}
					})
				}
			})

			t.Run("Then the aliases resolve to the same units", func(t *testing.T) {
				pairs := [][2]string{
					{"meter", "m"},
					{"metre", "m"},
					{"second", "s"},
					{"kelvin", "K"},
					{"ohm", "Ω"},
					{"inch", "in"},
					{"foot", "ft"},
					{"yard", "yd"},
					{"gram", "g"},
					{"tonne", "t"},
					{"pound", "lb"},
					{"litre", "L"},
					{"liter", "L"},
					{"l", "L"},
					{"minute", "min"},
					{"hour", "h"},
					{"day", "d"},
					{"degC", "°C"},
					{"degF", "°F"},
				}
				for _, pair := range pairs {
					t.Run(pair[0], func(t *testing.T) {
						alias, ok := SI().Unit(pair[0])
						if !ok {
							t.Fatalf("%q is not registered", pair[0])
						}
						canonical, ok := SI().Unit(pair[1])
						if !ok {
							t.Fatalf("%q is not registered", pair[1])
						}
						if !alias.Equal(canonical) {
							t.Errorf("%q resolved to %v, want %v", pair[0], alias, canonical)
						}
					})
				}
			})
		})

		t.Run("When derived units are compared with their definitions", func(t *testing.T) {
			t.Run("Then the coherent ones have factor 1", func(t *testing.T) {
				checks := []struct {
					unit string
					expr string
				}{
					{"N", "kg·m/s^2"},
					{"J", "kg·m^2/s^2"},
					{"W", "kg·m^2/s^3"},
					{"Pa", "kg/(m·s^2)"},
					{"Hz", "1/s"},
					{"C", "A·s"},
					{"V", "kg·m^2/(s^3·A)"},
					{"Ω", "kg·m^2/(s^3·A^2)"},
					{"F", "s^4·A^2/(kg·m^2)"},
				}
				for _, tc := range checks {
					t.Run(tc.unit, func(t *testing.T) {
						a := SI().MustUnit(tc.unit)
						b := SI().MustParseUnit(tc.expr)
						if a.Dimension() != b.Dimension() {
							t.Errorf("dimension %v != %v", a.Dimension(), b.Dimension())
						}
						if a.Factor().Cmp(b.Factor()) != 0 {
							t.Errorf("factor %v != %v", a.Factor(), b.Factor())
						}
					})
				}
			})
		})

		t.Run("When a physical calculation is performed end to end", func(t *testing.T) {
			t.Run("Then the units carry through", func(t *testing.T) {
				// Kinetic energy of a 1500 kg car at 100 km/h.
				mass := SI().MustParse("1500 kg")
				speed := SI().MustParse("100 km/h")
				v2, err := speed.Pow(2)
				if err != nil {
					t.Fatalf("Pow: %v", err)
				}
				energy, err := mass.Mul(v2)
				if err != nil {
					t.Fatalf("Mul: %v", err)
				}
				half, err := energy.Div(SI().MustParse("2"))
				if err != nil {
					t.Fatalf("Div: %v", err)
				}
				joules := half.MustIn(SI().MustUnit("J"))
				mps := 100000.0 / 3600
				want := 0.5 * 1500 * mps * mps
				if math.Abs(joules.Value()-want) > 1e-6 {
					t.Errorf("got %v J, want %v J", joules.Value(), want)
				}
				if joules.Dimension() != SI().MustUnit("J").Dimension() {
					t.Errorf("dimension = %v", joules.Dimension())
				}
			})

			t.Run("Then a rate calculation converts cleanly", func(t *testing.T) {
				distance := SI().MustParse("42.195 km")
				duration := SI().MustParse("2 h")
				pace, err := distance.Div(duration)
				if err != nil {
					t.Fatalf("Div: %v", err)
				}
				got := pace.MustIn(SI().MustParseUnit("m/s"))
				want := 42195.0 / 7200
				if math.Abs(got.Value()-want) > 1e-12 {
					t.Errorf("got %v, want %v", got.Value(), want)
				}
			})
		})
	})
}

// rat parses an exact rational literal for a test.
func rat(s string) *big.Rat {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		panic("malformed rational literal " + s)
	}
	return r
}

func TestSIBuilder(t *testing.T) {
	t.Run("Given the builder of the built-in units", func(t *testing.T) {
		t.Run("When it is handed valid rational forms", func(t *testing.T) {
			b := &siBuilder{r: NewRegistry()}
			t.Run("Then fractions, decimals and exponents all parse", func(t *testing.T) {
				if got := b.rat("5/9").RatString(); got != "5/9" {
					t.Errorf("5/9 = %v", got)
				}
				if got := b.rat("0.25").RatString(); got != "1/4" {
					t.Errorf("0.25 = %v", got)
				}
				if b.rat("1.602176634e-19").Sign() != 1 {
					t.Error("exponent notation failed")
				}
				if b.err != nil {
					t.Errorf("err = %v, want nil", b.err)
				}
			})
		})

		t.Run("When it is handed a malformed rational", func(t *testing.T) {
			b := &siBuilder{r: NewRegistry()}
			b.def("bad", "bad", "not a number", One)

			t.Run("Then it keeps ErrInvalidUnit rather than producing zero", func(t *testing.T) {
				if !errors.Is(b.err, ErrInvalidUnit) {
					t.Fatalf("err = %v, want ErrInvalidUnit", b.err)
				}
			})
			t.Run("Then every later call does nothing and keeps the first error", func(t *testing.T) {
				first := b.err
				m := b.base("metre", "m", Length)
				b.def("inch", "in", "254/10000", m)
				b.coherent("newton", "N", "m")
				b.affine("degree Celsius", "°C", "1", "5463/20", m)
				b.alias("meter", m)
				b.unit("nope")
				if len(b.r.Units()) != 0 {
					t.Errorf("Units = %v, want none", b.r.Units())
				}
				if !errors.Is(b.err, first) {
					t.Errorf("err = %v, want the first error %v", b.err, first)
				}
			})
		})

		t.Run("When it looks up a unit it never registered", func(t *testing.T) {
			b := &siBuilder{r: NewRegistry()}
			b.unit("nope")

			t.Run("Then it keeps ErrUnknownUnit", func(t *testing.T) {
				if !errors.Is(b.err, ErrUnknownUnit) {
					t.Fatalf("err = %v, want ErrUnknownUnit", b.err)
				}
			})
		})

		t.Run("When an expression does not parse", func(t *testing.T) {
			b := &siBuilder{r: NewRegistry()}
			b.coherent("newton", "N", "kg·m")

			t.Run("Then it keeps the parse error", func(t *testing.T) {
				if !errors.Is(b.err, ErrUnknownUnit) {
					t.Fatalf("err = %v, want ErrUnknownUnit", b.err)
				}
			})
		})
	})
}
