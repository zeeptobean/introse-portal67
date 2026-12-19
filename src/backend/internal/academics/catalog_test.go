package academics

import (
	"encoding/json"
	"testing"
)

func TestCatalogJSON(t *testing.T) {
	const id = 9007199254740993
	tests := []struct {
		name string
		item any
		want string
	}{
		{
			name: "program",
			item: Program{ID: id, ProgramCode: "IT", ProgramName: "Information Technology", ProgramType: "STANDARD", FacultyID: 2},
			want: `{"id":"9007199254740993","program_code":"IT","program_name":"Information Technology","program_type":"STANDARD","faculty_id":"2"}`,
		},
		{
			name: "classroom",
			item: CatalogClassroom{
				Classroom:    Classroom{ID: id, RoomCode: "E101", Building: "E", Campus: "CS1_NV_CU"},
				RoomCapacity: 40,
				RoomType:     "THEORY",
			},
			want: `{"id":"9007199254740993","room_code":"E101","building":"E","campus":"CS1_NV_CU","room_capacity":40,"room_type":"THEORY"}`,
		},
		{
			name: "course without lab",
			item: CatalogCourse{Course: Course{ID: id, Code: "IT101", Name: "Introduction to IT", Credits: 3, Kind: KindCourse}},
			want: `{"id":"9007199254740993","code":"IT101","name":"Introduction to IT","credits":3,"kind":"course","has_lab":false}`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := json.Marshal(test.item)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != test.want {
				t.Errorf("JSON = %s, want %s", got, test.want)
			}
		})
	}
}
