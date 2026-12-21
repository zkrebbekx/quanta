package quanta

import "testing"

func BenchmarkConvertSameDimension(b *testing.B) {
	si := SI()
	from, to := si.MustUnit("mi"), si.MustUnit("m")
	q := New(26.2, from)
	b.ReportAllocs()
	for b.Loop() {
		q.MustIn(to)
	}
}

func BenchmarkConvertChain(b *testing.B) {
	si := SI()
	q := New(26.2, si.MustUnit("mi"))
	ft, nmi, m := si.MustUnit("ft"), si.MustUnit("nmi"), si.MustUnit("m")
	b.ReportAllocs()
	for b.Loop() {
		q.MustIn(ft).MustIn(nmi).MustIn(m)
	}
}

func BenchmarkConvertAffine(b *testing.B) {
	si := SI()
	degC, degF := si.MustUnit("°C"), si.MustUnit("°F")
	q := New(21.5, degC)
	b.ReportAllocs()
	for b.Loop() {
		q.MustIn(degF)
	}
}

func BenchmarkAdd(b *testing.B) {
	si := SI()
	x := New(1, si.MustUnit("km"))
	y := New(500, si.MustUnit("m"))
	b.ReportAllocs()
	for b.Loop() {
		_, _ = x.Add(y)
	}
}

func BenchmarkMul(b *testing.B) {
	si := SI()
	x := New(3, si.MustUnit("m"))
	y := New(4, si.MustUnit("s"))
	b.ReportAllocs()
	for b.Loop() {
		_, _ = x.Mul(y)
	}
}

func BenchmarkCmp(b *testing.B) {
	si := SI()
	x := New(1, si.MustUnit("km"))
	y := New(999, si.MustUnit("m"))
	b.ReportAllocs()
	for b.Loop() {
		x.Equal(y)
	}
}

func BenchmarkLookupSymbol(b *testing.B) {
	si := SI()
	b.ReportAllocs()
	for b.Loop() {
		_, _ = si.Unit("m")
	}
}

func BenchmarkLookupPrefixed(b *testing.B) {
	si := SI()
	b.ReportAllocs()
	for b.Loop() {
		_, _ = si.Unit("km")
	}
}

func BenchmarkParseUnitSimple(b *testing.B) {
	si := SI()
	b.ReportAllocs()
	for b.Loop() {
		si.MustParseUnit("m")
	}
}

func BenchmarkParseUnitCompound(b *testing.B) {
	si := SI()
	b.ReportAllocs()
	for b.Loop() {
		si.MustParseUnit("kg·m/s^2")
	}
}

func BenchmarkParseQuantity(b *testing.B) {
	si := SI()
	b.ReportAllocs()
	for b.Loop() {
		si.MustParse("9.81 m/s^2")
	}
}

func BenchmarkQuantityString(b *testing.B) {
	si := SI()
	q := New(9.81, si.MustParseUnit("m/s^2"))
	b.ReportAllocs()
	for b.Loop() {
		_ = q.String()
	}
}

func BenchmarkDimensionMul(b *testing.B) {
	x, y := Length.Div(Time), Mass.Mul(Time)
	b.ReportAllocs()
	for b.Loop() {
		_ = x.Mul(y)
	}
}

func BenchmarkSIRegistry(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		SI().MustUnit("m")
	}
}
