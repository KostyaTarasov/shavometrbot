package main

import (
	"testing"
)

func TestReadApprovedPreview(t *testing.T) {
	city, places, err := readApprovedPreview([]byte(`{
		"city": {"Name":"Тбилиси"},
		"places": [
			{"OSMID":1,"status":"Шаурма указана в OSM","approved":false},
			{"OSMID":2,"status":"Проверить меню","approved":true}
		]
	}`))
	if err != nil || city.Name != "Тбилиси" || len(places) != 1 || places[0].OSMID != 2 {
		t.Fatalf("должна пройти только явно одобренная позиция: %+v, %+v, %v", city, places, err)
	}
	if _, _, err := readApprovedPreview([]byte(`{"places":[{"OSMID":1}]}`)); err == nil {
		t.Fatal("файл без одобренных позиций должен отклоняться")
	}
}
