package masking

import (
	"testing"
)

func TestMaskAccountNumber(t *testing.T) {
	tests := []struct {
		name          string
		accountNumber string
		want          string
	}{
		{
			name:          "standard account number",
			accountNumber: "1234567890",
			want:          "****7890",
		},
		{
			name:          "short account number",
			accountNumber: "1234",
			want:          "****",
		},
		{
			name:          "very short",
			accountNumber: "123",
			want:          "****",
		},
		{
			name:          "empty",
			accountNumber: "",
			want:          "",
		},
		{
			name:          "long account number",
			accountNumber: "12345678901234567890",
			want:          "****7890",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MaskAccountNumber(tt.accountNumber)
			if got != tt.want {
				t.Errorf("MaskAccountNumber() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMaskIBAN(t *testing.T) {
	tests := []struct {
		name string
		iban string
		want string
	}{
		{
			name: "German IBAN",
			iban: "DE89370400440532013000",
			want: "****3000",
		},
		{
			name: "French IBAN",
			iban: "FR7630006000011234567890189",
			want: "****0189",
		},
		{
			name: "short IBAN",
			iban: "FR76",
			want: "****",
		},
		{
			name: "empty",
			iban: "",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MaskIBAN(tt.iban)
			if got != tt.want {
				t.Errorf("MaskIBAN() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMaskSwiftCode(t *testing.T) {
	tests := []struct {
		name      string
		swiftCode string
		want      string
	}{
		{
			name:      "standard SWIFT",
			swiftCode: "BNPAFRPP",
			want:      "BNPA****",
		},
		{
			name:      "short SWIFT",
			swiftCode: "BNPA",
			want:      "BNPA",
		},
		{
			name:      "very short",
			swiftCode: "BNP",
			want:      "BNP",
		},
		{
			name:      "empty",
			swiftCode: "",
			want:      "",
		},
		{
			name:      "11 character SWIFT",
			swiftCode: "BNPAFRPPXXX",
			want:      "BNPA*******",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MaskSwiftCode(tt.swiftCode)
			if got != tt.want {
				t.Errorf("MaskSwiftCode() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMaskPassportNumber(t *testing.T) {
	tests := []struct {
		name           string
		passportNumber string
		want           string
	}{
		{
			name:           "standard passport",
			passportNumber: "AB123456",
			want:           "****3456",
		},
		{
			name:           "US passport",
			passportNumber: "123456789",
			want:           "****6789",
		},
		{
			name:           "short",
			passportNumber: "AB12",
			want:           "****",
		},
		{
			name:           "empty",
			passportNumber: "",
			want:           "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MaskPassportNumber(tt.passportNumber)
			if got != tt.want {
				t.Errorf("MaskPassportNumber() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMaskEmail(t *testing.T) {
	tests := []struct {
		name  string
		email string
		want  string
	}{
		{
			name:  "standard email",
			email: "john.doe@example.com",
			want:  "j****@example.com",
		},
		{
			name:  "single char local part",
			email: "j@example.com",
			want:  "j****@example.com",
		},
		{
			name:  "empty",
			email: "",
			want:  "",
		},
		{
			name:  "invalid email",
			email: "not-an-email",
			want:  "not-an-email",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MaskEmail(tt.email)
			if got != tt.want {
				t.Errorf("MaskEmail() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMaskPhoneNumber(t *testing.T) {
	tests := []struct {
		name  string
		phone string
		want  string
	}{
		{
			name:  "standard phone",
			phone: "1234567890",
			want:  "****7890",
		},
		{
			name:  "formatted phone",
			phone: "+1 (234) 567-8901",
			want:  "****8901",
		},
		{
			name:  "short phone",
			phone: "1234",
			want:  "****",
		},
		{
			name:  "empty",
			phone: "",
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MaskPhoneNumber(tt.phone)
			if got != tt.want {
				t.Errorf("MaskPhoneNumber() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetLast4(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{
			name:  "standard",
			value: "1234567890",
			want:  "7890",
		},
		{
			name:  "exactly 5 chars",
			value: "12345",
			want:  "2345",
		},
		{
			name:  "4 chars",
			value: "1234",
			want:  "",
		},
		{
			name:  "less than 4",
			value: "123",
			want:  "",
		},
		{
			name:  "empty",
			value: "",
			want:  "",
		},
		{
			name:  "unicode",
			value: "日本語テスト",
			want:  "語テスト", // 6 chars, last 4 = "語テスト"
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetLast4(tt.value)
			if got != tt.want {
				t.Errorf("GetLast4() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetFirst4(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{
			name:  "standard",
			value: "1234567890",
			want:  "1234",
		},
		{
			name:  "exactly 4 chars",
			value: "1234",
			want:  "1234",
		},
		{
			name:  "less than 4",
			value: "123",
			want:  "123",
		},
		{
			name:  "empty",
			value: "",
			want:  "",
		},
		{
			name:  "unicode",
			value: "日本語テスト",
			want:  "日本語テ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetFirst4(tt.value)
			if got != tt.want {
				t.Errorf("GetFirst4() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDataMasker_LevelFull(t *testing.T) {
	masker := NewDataMasker(MaskingOptions{
		Level: LevelFull,
	})

	value := "sensitive-data"
	got := masker.Mask(value)
	if got != value {
		t.Errorf("Mask() with LevelFull = %q, want %q", got, value)
	}
}

func TestDataMasker_LevelHidden(t *testing.T) {
	masker := NewDataMasker(MaskingOptions{
		Level:          LevelHidden,
		MinMaskedChars: 4,
	})

	value := "sensitive-data"
	got := masker.Mask(value)
	if got != "****" {
		t.Errorf("Mask() with LevelHidden = %q, want %q", got, "****")
	}
}

func TestDataMasker_LevelHiddenPreserveLength(t *testing.T) {
	masker := NewDataMasker(MaskingOptions{
		Level:          LevelHidden,
		PreserveLength: true,
	})

	value := "secret"
	got := masker.Mask(value)
	want := "******"
	if got != want {
		t.Errorf("Mask() with LevelHidden PreserveLength = %q, want %q", got, want)
	}
}

func TestDataMasker_LevelPartialPreserveLength(t *testing.T) {
	masker := NewDataMasker(MaskingOptions{
		Level:          LevelPartial,
		VisibleChars:   4,
		PreserveLength: true,
	})

	value := "1234567890"
	got := masker.Mask(value)
	want := "******7890"
	if got != want {
		t.Errorf("Mask() with LevelPartial PreserveLength = %q, want %q", got, want)
	}
}

func TestDataMasker_CustomMaskChar(t *testing.T) {
	masker := NewDataMasker(MaskingOptions{
		Level:        LevelPartial,
		VisibleChars: 4,
		MaskChar:     'X',
	})

	value := "1234567890"
	got := masker.Mask(value)
	want := "XXXX7890"
	if got != want {
		t.Errorf("Mask() with custom mask char = %q, want %q", got, want)
	}
}

func TestNewSensitiveField(t *testing.T) {
	tests := []struct {
		name        string
		value       string
		isEncrypted bool
		wantHas     bool
		wantLast4   string
	}{
		{
			name:        "with value encrypted",
			value:       "1234567890",
			isEncrypted: true,
			wantHas:     true,
			wantLast4:   "7890",
		},
		{
			name:        "with value not encrypted",
			value:       "1234567890",
			isEncrypted: false,
			wantHas:     true,
			wantLast4:   "7890",
		},
		{
			name:        "empty value",
			value:       "",
			isEncrypted: false,
			wantHas:     false,
			wantLast4:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewSensitiveField(tt.value, tt.isEncrypted)
			if got.HasValue != tt.wantHas {
				t.Errorf("NewSensitiveField().HasValue = %v, want %v", got.HasValue, tt.wantHas)
			}
			if got.Last4 != tt.wantLast4 {
				t.Errorf("NewSensitiveField().Last4 = %q, want %q", got.Last4, tt.wantLast4)
			}
			if got.IsEncrypted != tt.isEncrypted {
				t.Errorf("NewSensitiveField().IsEncrypted = %v, want %v", got.IsEncrypted, tt.isEncrypted)
			}
		})
	}
}
