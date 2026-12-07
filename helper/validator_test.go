package helper

import "testing"

func TestValidateStruct_UsesJSONFieldNames(t *testing.T) {
	type sampleReq struct {
		CategoryID int64  `json:"category_id" validate:"required,gt=0"`
		Title      string `json:"title,omitempty" validate:"required,min=3"`
		PlainField string `validate:"required"`
	}

	fields := ValidateStruct(sampleReq{})
	if fields == nil {
		t.Fatal("ValidateStruct() = nil, ingin error validasi")
	}

	if _, ok := fields["category_id"]; !ok {
		t.Errorf("key 'category_id' tidak ditemukan, got: %#v", fields)
	}
	if _, ok := fields["title"]; !ok {
		t.Errorf("key 'title' tidak ditemukan, got: %#v", fields)
	}
	if _, ok := fields["PlainField"]; !ok {
		t.Errorf("fallback key 'PlainField' tidak ditemukan, got: %#v", fields)
	}
	if _, ok := fields["CategoryID"]; ok {
		t.Errorf("key lama 'CategoryID' masih muncul: %#v", fields)
	}
}
