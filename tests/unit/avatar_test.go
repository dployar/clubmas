package unit_test

import (
	"strings"
	"testing"

	"app/services/avatars"
)

func TestInitialsDerivesUpToTwoLetters(t *testing.T) {
	cases := map[string]string{
		"Ana Benítez":        "AB",
		"  Tech Paraguay SA": "TP",
		"ClubMás":            "C",
		"":                   "?",
		"   ":                "?",
		"123 456":            "14",
	}

	for name, want := range cases {
		if got := avatars.Initials(name); got != want {
			t.Errorf("Initials(%q) = %q, se esperaba %q", name, got, want)
		}
	}
}

func TestCloudinaryURLsTransformEverySize(t *testing.T) {
	builder := avatars.CloudinaryURLs{CloudName: "clubmas"}

	for _, size := range []avatars.Size{avatars.SizeSmall, avatars.SizeMedium, avatars.SizeLarge} {
		url := builder.URL("clubmas/users/1/abc", size)

		dimension := size.PixelSize()
		for _, part := range []string{
			"https://res.cloudinary.com/clubmas/image/upload/",
			"c_fill",
			"g_face",
			"w_" + itoa(dimension),
			"h_" + itoa(dimension),
			"f_auto",
			"q_auto",
			"clubmas/users/1/abc",
		} {
			if !strings.Contains(url, part) {
				t.Fatalf("URL %q no contiene %q", url, part)
			}
		}
	}
}

func TestCloudinaryURLsNeverReturnsOriginal(t *testing.T) {
	builder := avatars.CloudinaryURLs{CloudName: "clubmas"}

	url := builder.URL("clubmas/users/1/abc", avatars.SizeMedium)
	if !strings.Contains(url, "/image/upload/") {
		t.Fatalf("la URL debe pasar por la entrega transformada: %q", url)
	}
	if strings.HasSuffix(url, "/clubmas/users/1/abc") && !strings.Contains(url, "w_") {
		t.Fatalf("la URL no debe ser el archivo original: %q", url)
	}

	if empty := builder.URL("", avatars.SizeSmall); empty != "" {
		t.Fatalf("sin public_id la URL debe ser vacía, se obtuvo %q", empty)
	}
}

func TestCloudinaryURLsPassThroughAbsoluteURLs(t *testing.T) {
	builder := avatars.CloudinaryURLs{CloudName: "clubmas"}
	external := "https://images.unsplash.com/photo-1500648767791-00dcc994a43e?w=256"

	if got := builder.URL(external, avatars.SizeLarge); got != external {
		t.Fatalf("URL externa = %q, se esperaba %q sin transformar", got, external)
	}
}

func TestTargetFolderFollowsDataModel(t *testing.T) {
	cases := []struct {
		target avatars.Target
		want   string
	}{
		{avatars.Target{Kind: avatars.KindUser, ID: 7, RootFolder: "nonify/development"}, "nonify/development/users/avatars"},
		{avatars.Target{Kind: avatars.KindOrganization, ID: 12, RootFolder: "nonify/development"}, "nonify/development/organizations/avatars"},
		{avatars.Target{Kind: avatars.KindMerchant, ID: 3, RootFolder: "nonify/production"}, "nonify/production/merchants/avatars"},
		{avatars.Target{Kind: avatars.KindUser, ID: 7}, "nonify/development/users/avatars"},
	}

	for _, tc := range cases {
		if got := tc.target.Folder(); got != tc.want {
			t.Errorf("Folder() = %q, se esperaba %q", got, tc.want)
		}
	}
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}

	var digits []byte
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}

	return string(digits)
}
