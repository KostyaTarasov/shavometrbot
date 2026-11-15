package main

import (
	"testing"
)

func TestReadPreview(t *testing.T) {
	city, places, err := readPreview([]byte(`{
		"city": {"Name":"Тбилиси"},
		"places": [
			{"OSMID":1,"status":"Шаурма указана в OSM","approved":false},
			{"OSMID":2,"status":"Проверить меню"},
			{"OSMID":3,"shawarma_tagged":true}
		]
	}`))
	if err != nil || city.Name != "Тбилиси" || len(places) != 3 {
		t.Fatalf("должны пройти все позиции: %+v, %+v, %v", city, places, err)
	}
	for i, want := range []bool{true, false, true} {
		if places[i].OSMID != int64(i+1) || places[i].ShawarmaTagged != want {
			t.Errorf("позиция %d: %+v, ожидался признак шаурмы %v", i, places[i], want)
		}
	}
	if _, _, err := readPreview([]byte(`{"places":[]}`)); err == nil {
		t.Fatal("пустой предпросмотр должен отклоняться")
	}
}
