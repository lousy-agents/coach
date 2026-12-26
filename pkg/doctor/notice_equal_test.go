package doctor

import (
	"reflect"
	"testing"
)

// TestNoticeDetailEqualComparesEveryField fails when a field is added to NoticeDetail and left out of equal, which
// noticeImportTarget relies on now that a slice keeps == from comparing notices.
func TestNoticeDetailEqualComparesEveryField(t *testing.T) {
	detailType := reflect.TypeFor[NoticeDetail]()
	for i := range detailType.NumField() {
		var changed NoticeDetail
		field := reflect.ValueOf(&changed).Elem().Field(i)
		switch field.Kind() {
		case reflect.String:
			field.SetString("x")
		case reflect.Int, reflect.Int64:
			field.SetInt(1)
		case reflect.Bool:
			field.SetBool(true)
		case reflect.Slice:
			field.Set(reflect.ValueOf([]string{"x"}))
		default:
			t.Fatalf("NoticeDetail.%s has a kind this test cannot change", detailType.Field(i).Name)
		}

		if (NoticeDetail{}).equal(changed) {
			t.Errorf("equal ignores NoticeDetail.%s", detailType.Field(i).Name)
		}
	}
}
