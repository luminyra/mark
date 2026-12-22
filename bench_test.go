package mark

import "testing"

func BenchmarkNew(b *testing.B) {
	for b.Loop() {
		New[payment]()
	}
}

func BenchmarkIDString(b *testing.B) {
	id := New[payment]()
	for b.Loop() {
		_ = id.String()
	}
}

func BenchmarkIDAppendText(b *testing.B) {
	id := New[payment]()
	buf := make([]byte, 0, 64)
	for b.Loop() {
		_, _ = id.AppendText(buf)
	}
}

func BenchmarkParse(b *testing.B) {
	for b.Loop() {
		_, _ = Parse[payment](sampleText)
	}
}

func BenchmarkCodeNew(b *testing.B) {
	format := CodeFormat{Group: 4, Check: true}
	for b.Loop() {
		format.New()
	}
}

func BenchmarkCodeParse(b *testing.B) {
	format := CodeFormat{Group: 4, Check: true}
	code := format.New()
	for b.Loop() {
		_, _ = format.Parse(code)
	}
}

func BenchmarkScramblerEncode(b *testing.B) {
	s := mustScrambler(b, testKey, "orders", 64)
	for b.Loop() {
		_, _ = s.Encode(123456789)
	}
}

func BenchmarkScramblerDecode(b *testing.B) {
	s := mustScrambler(b, testKey, "orders", 64)
	text, _ := s.Encode(123456789)
	for b.Loop() {
		_, _ = s.Decode(text)
	}
}

func BenchmarkVerifyLuhn(b *testing.B) {
	for b.Loop() {
		_ = VerifyLuhn("4111111111111111")
	}
}

func BenchmarkVerifyVerhoeff(b *testing.B) {
	for b.Loop() {
		_ = VerifyVerhoeff("1234567890120")
	}
}
