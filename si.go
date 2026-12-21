package quanta

import (
	"fmt"
	"math/big"
)

// SI returns a registry preloaded with the SI base and derived units plus the
// common non-SI units that appear alongside them: imperial and US customary
// lengths, masses and volumes, the pressure, energy and information units in
// everyday use, and the two affine temperature scales.
//
// Each call builds and returns a fresh registry, so callers may extend the
// result — with [Registry.Define] and friends — without affecting anyone else.
// Building costs a few tens of microseconds; hoist the result out of hot loops
// rather than calling SI repeatedly.
//
// Some notes on the choices made:
//
//   - The coherent SI unit of mass is the kilogram, so "kg" is registered as
//     the base unit with factor 1 and is not itself prefixable. The gram is a
//     derived unit of 1/1000 kg, and it is the gram that carries prefixes, so
//     "mg" is 10⁻⁶ kg, exactly as SI intends.
//   - Information units (bit, byte) have no SI dimension, so they are modelled
//     as dimensionless. They are the only units that accept binary prefixes,
//     so "MiB" resolves but "Mim" does not.
//   - Temperature differences are expressed with the kelvin, or with the
//     linear delta units "Δ°C" and "Δ°F". See [Unit.Delta].
//   - The US and imperial gallons differ, so neither claims the symbol "gal";
//     they are "gal_US" and "gal_UK".
func SI() *Registry {
	b := &siBuilder{r: NewRegistry()}
	b.baseUnits()
	b.derivedUnits()
	b.lengths()
	b.masses()
	b.times()
	b.volumes()
	b.pressureAndEnergy()
	b.temperatures()
	b.information()
	if b.err != nil {
		// The table is fixed and the tests define every unit in it, so an
		// error here is a bug in quanta, not something a caller can handle.
		// ast-grep-ignore: no-panic-in-library
		panic(b.err)
	}
	return b.r
}

// siBuilder registers the built-in units. It keeps the first error, and every
// call after an error does nothing, so [SI] checks once at the end.
type siBuilder struct {
	r   *Registry
	err error
}

// rat parses an exact rational from a decimal or fractional string such as
// "0.45359237" or "5/9".
func (b *siBuilder) rat(s string) *big.Rat {
	r, ok := new(big.Rat).SetString(s)
	if !ok && b.err == nil {
		b.err = fmt.Errorf("%w: malformed rational literal %q", ErrInvalidUnit, s)
	}
	return r
}

// base registers a coherent base unit.
func (b *siBuilder) base(name, symbol string, d Dimension, opts ...Option) Unit {
	if b.err != nil {
		return Unit{}
	}
	u, err := b.r.DefineBase(name, symbol, d, opts...)
	b.err = err
	return u
}

// def registers factor units of base, with factor as a rational literal.
func (b *siBuilder) def(name, symbol, factor string, base Unit, opts ...Option) Unit {
	f := b.rat(factor)
	if b.err != nil {
		return Unit{}
	}
	u, err := b.r.Define(name, symbol, f, base, opts...)
	b.err = err
	return u
}

// coherent registers a unit equal to one of the unit expression expr.
func (b *siBuilder) coherent(name, symbol, expr string) Unit {
	return b.def(name, symbol, "1", b.expr(expr))
}

// expr parses a unit expression over the units registered so far.
func (b *siBuilder) expr(s string) Unit {
	if b.err != nil {
		return Unit{}
	}
	u, err := b.r.ParseUnit(s)
	b.err = err
	return u
}

// affine registers a unit with its own zero point.
func (b *siBuilder) affine(name, symbol, factor, offset string, base Unit) Unit {
	f, o := b.rat(factor), b.rat(offset)
	if b.err != nil {
		return Unit{}
	}
	u, err := b.r.DefineAffine(name, symbol, f, o, base)
	b.err = err
	return u
}

// alias registers another symbol for u.
func (b *siBuilder) alias(symbol string, u Unit) {
	if b.err != nil {
		return
	}
	b.err = b.r.Alias(symbol, u)
}

// unit looks up a unit the builder registered earlier.
func (b *siBuilder) unit(symbol string) Unit {
	u, ok := b.r.Unit(symbol)
	if !ok && b.err == nil {
		b.err = fmt.Errorf("%w: %q", ErrUnknownUnit, symbol)
	}
	return u
}

func (b *siBuilder) baseUnits() {
	m := b.base("metre", "m", Length)
	// The kilogram already carries a prefix, so it does not take another; the
	// gram below is the prefixable unit of mass.
	b.base("kilogram", "kg", Mass, NoPrefix())
	s := b.base("second", "s", Time)
	b.base("ampere", "A", Current)
	k := b.base("kelvin", "K", Temperature)
	b.base("mole", "mol", Amount)
	b.base("candela", "cd", LuminousIntensity)

	b.alias("meter", m)
	b.alias("metre", m)
	b.alias("second", s)
	b.alias("kelvin", k)
}

func (b *siBuilder) derivedUnits() {
	b.coherent("newton", "N", "kg·m/s^2")
	b.coherent("joule", "J", "N·m")
	b.coherent("watt", "W", "J/s")
	b.coherent("pascal", "Pa", "N/m^2")
	b.coherent("hertz", "Hz", "1/s")
	b.coherent("coulomb", "C", "A·s")
	b.coherent("volt", "V", "W/A")
	ohm := b.coherent("ohm", "Ω", "V/A")
	b.coherent("farad", "F", "C/V")
	b.alias("ohm", ohm)
}

// lengths registers the imperial lengths. Each is exact by international
// agreement: the inch is exactly 25.4 mm, and everything else follows from it.
func (b *siBuilder) lengths() {
	m := b.unit("m")
	inch := b.def("inch", "in", "254/10000", m, NoPrefix())
	foot := b.def("foot", "ft", "12", inch, NoPrefix())
	yard := b.def("yard", "yd", "3", foot, NoPrefix())
	b.def("mile", "mi", "1760", yard, NoPrefix())
	b.def("nautical mile", "nmi", "1852", m, NoPrefix())
	b.alias("inch", inch)
	b.alias("foot", foot)
	b.alias("yard", yard)
}

func (b *siBuilder) masses() {
	kg := b.unit("kg")
	gram := b.def("gram", "g", "1/1000", kg)
	tonne := b.def("tonne", "t", "1000", kg, NoPrefix())
	pound := b.def("pound", "lb", "45359237/100000000", kg, NoPrefix())
	b.def("ounce", "oz", "1/16", pound, NoPrefix())
	b.def("stone", "st", "14", pound, NoPrefix())
	b.alias("gram", gram)
	b.alias("tonne", tonne)
	b.alias("pound", pound)
}

func (b *siBuilder) times() {
	minute := b.def("minute", "min", "60", b.unit("s"), NoPrefix())
	hour := b.def("hour", "h", "60", minute, NoPrefix())
	day := b.def("day", "d", "24", hour, NoPrefix())
	b.alias("minute", minute)
	b.alias("hour", hour)
	b.alias("day", day)
}

func (b *siBuilder) volumes() {
	litre := b.def("litre", "L", "1/1000", b.expr("m^3"))
	b.alias("l", litre)
	b.alias("litre", litre)
	b.alias("liter", litre)
	// 231 cubic inches exactly, and 4.54609 L exactly.
	b.def("US gallon", "gal_US", "3785411784/1000000000", litre, NoPrefix())
	b.def("imperial gallon", "gal_UK", "454609/100000", litre, NoPrefix())
}

func (b *siBuilder) pressureAndEnergy() {
	pascal := b.unit("Pa")
	joule := b.unit("J")
	b.def("bar", "bar", "100000", pascal)
	b.def("atmosphere", "atm", "101325", pascal, NoPrefix())
	b.def("calorie", "cal", "4184/1000", joule)
	b.def("watt-hour", "Wh", "3600", joule)
	// The 2019 SI redefinition fixed the elementary charge exactly, so the
	// electronvolt is an exact number of joules.
	b.def("electronvolt", "eV", "1.602176634e-19", joule)
}

func (b *siBuilder) temperatures() {
	k := b.unit("K")
	degC := b.affine("degree Celsius", "°C", "1", "5463/20", k)
	degF := b.affine("degree Fahrenheit", "°F", "5/9", "45967/180", k)
	b.alias("degC", degC)
	b.alias("degF", degF)
	// Linear counterparts for temperature differences.
	b.def("delta degree Celsius", "Δ°C", "1", k, NoPrefix())
	b.def("delta degree Fahrenheit", "Δ°F", "5/9", k, NoPrefix())
}

func (b *siBuilder) information() {
	bit := b.base("bit", "bit", Dimensionless, BinaryPrefix())
	b.def("byte", "B", "8", bit, BinaryPrefix())
}
