package mask

import "testing"

func TestSensitiveMasks(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"phone", Phone("13812345678"), "138****5678"},
		{"email", Email("alice@example.com"), "a***@example.com"},
		{"id", IDCard("110101199001011234"), "110***********1234"},
		{"bank", BankCard("6222021234567890"), "**** **** **** 7890"},
		{"address", Address("北京市朝阳区建国路88号"), "北京市朝阳区****"},
	}
	for _, test := range cases {
		if test.got != test.want {
			t.Fatalf("%s: got %q, want %q", test.name, test.got, test.want)
		}
	}
}

func TestEmptyMaskKeepsValue(t *testing.T) {
	if Phone("") != "" || Email("") != "" || IDCard("") != "" || BankCard("") != "" || Address("") != "" {
		t.Fatal("empty values should stay empty")
	}
}

func TestMaskDegenerateValues(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"short phone", Phone("1234567"), "1*****7"},
		{"tiny phone", Phone("1234"), "1**4"},
		{"invalid email", Email("secret"), "***"},
		{"empty local email", Email("@example.com"), "***"},
		{"short id", IDCard("1234567"), "1*****7"},
		{"tiny bank", BankCard("1234"), "****"},
		{"short address", Address("北京市"), "北*市"},
		{"tiny address", Address("北京"), "**"},
	}
	for _, test := range cases {
		if test.got != test.want {
			t.Fatalf("%s: got %q, want %q", test.name, test.got, test.want)
		}
	}
}
