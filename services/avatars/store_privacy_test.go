package avatars

import "testing"

func TestDeleteDeliveryTypesCoversLegacyUploadAndAuthenticated(t *testing.T) {
	authTypes := deleteDeliveryTypes("nonify/production/users/avatars/abc")
	if len(authTypes) != 2 || authTypes[0] != "authenticated" || authTypes[1] != "upload" {
		t.Fatalf("tipos de borrado para avatar personal: %#v", authTypes)
	}
	orgTypes := deleteDeliveryTypes("nonify/production/organizations/avatars/abc")
	if len(orgTypes) != 2 || orgTypes[0] != "authenticated" || orgTypes[1] != "upload" {
		t.Fatalf("tipos de borrado para organización: %#v", orgTypes)
	}
	merchantTypes := deleteDeliveryTypes("nonify/production/merchants/avatars/abc")
	if len(merchantTypes) != 1 || merchantTypes[0] != "upload" {
		t.Fatalf("tipos de borrado para comercio: %#v", merchantTypes)
	}
	if upload := deliveryTypeFor(KindUser); upload != "authenticated" {
		t.Fatalf("usuarios deben subirse authenticated: %q", upload)
	}
	if org := deliveryTypeFor(KindOrganization); org != "authenticated" {
		t.Fatalf("organizaciones deben subirse authenticated: %q", org)
	}
	if merchant := deliveryTypeFor(KindMerchant); merchant != "upload" {
		t.Fatalf("comercios deben permanecer upload: %q", merchant)
	}
}
