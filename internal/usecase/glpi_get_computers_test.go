package usecase

import (
	"reflect"
	"testing"

	"github.com/saygik/go-userinfo/internal/entity"
)

func TestGLPIAccessibleEntities(t *testing.T) {
	entities := []entity.GLPIEntity{
		{Id: 0, Completename: "Root entity", Ancestors: "[]"},
		{Id: 1, Completename: "Организация 1", Ancestors: "[0]"},
		{Id: 2, Completename: "Организация 1 / Отдел", Ancestors: "[0,1]"},
		{Id: 3, Completename: "Организация 2", Ancestors: "[0]"},
	}

	t.Run("self-service profile is ignored", func(t *testing.T) {
		got := glpiAccessibleEntities([]entity.GLPIUserProfile{
			{Id: glpiSelfServiceProfileID, Eid: 1, Recursive: true},
		}, entities)
		if len(got) != 0 {
			t.Fatalf("got %d entities, want 0", len(got))
		}
	})

	t.Run("non recursive profile gives only its entity", func(t *testing.T) {
		got := glpiAccessibleEntities([]entity.GLPIUserProfile{
			{Id: 3, Eid: 1},
		}, entities)
		want := []entity.GLPIEntity{entities[1]}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	})

	t.Run("recursive profile gives entity and descendants", func(t *testing.T) {
		got := glpiAccessibleEntities([]entity.GLPIUserProfile{
			{Id: 3, Eid: 1, Recursive: true},
		}, entities)
		want := []entity.GLPIEntity{entities[1], entities[2]}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	})

	t.Run("profiles are combined", func(t *testing.T) {
		got := glpiAccessibleEntities([]entity.GLPIUserProfile{
			{Id: 3, Eid: 1, Recursive: true},
			{Id: 5, Eid: 3},
		}, entities)
		want := []entity.GLPIEntity{entities[1], entities[2], entities[3]}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	})
}

func TestGLPIFilterEntities(t *testing.T) {
	entities := []entity.GLPIEntity{
		{Id: 0, Completename: "БЖД", Ancestors: "[]"},
		{Id: 1, Completename: "БЖД / Организация 1", Ancestors: "[0]"},
		{Id: 2, Completename: "БЖД / Организация 2", Ancestors: "[0]"},
		{Id: 7, Completename: "БЖД / Организация 1 / Отдел", Ancestors: "[0,1]"},
		{Id: 8, Completename: "БЖД / Организация 2 / Отдел", Ancestors: "[0,2]"},
	}

	t.Run("root is excluded, descendants are grouped by top level", func(t *testing.T) {
		accessible := glpiAccessibleEntities([]entity.GLPIUserProfile{
			{Id: 3, Eid: 0, Recursive: true},
		}, entities)
		got := glpiFilterEntities(accessible, entities)
		want := []entity.GLPIEntityFilter{
			{Id: 1, Completename: "БЖД / Организация 1", EntityIDs: []int{1, 7}},
			{Id: 2, Completename: "БЖД / Организация 2", EntityIDs: []int{2, 8}},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	})

	t.Run("child organization belongs to its top level", func(t *testing.T) {
		accessible := glpiAccessibleEntities([]entity.GLPIUserProfile{
			{Id: 3, Eid: 7},
		}, entities)
		got := glpiFilterEntities(accessible, entities)
		want := []entity.GLPIEntityFilter{
			{Id: 1, Completename: "БЖД / Организация 1", EntityIDs: []int{1, 7}},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	})

	t.Run("top level organization includes itself", func(t *testing.T) {
		accessible := glpiAccessibleEntities([]entity.GLPIUserProfile{
			{Id: 3, Eid: 1},
		}, entities)
		got := glpiFilterEntities(accessible, entities)
		want := []entity.GLPIEntityFilter{
			{Id: 1, Completename: "БЖД / Организация 1", EntityIDs: []int{1}},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	})

	t.Run("root only gives no filter items", func(t *testing.T) {
		accessible := glpiAccessibleEntities([]entity.GLPIUserProfile{
			{Id: 3, Eid: 0},
		}, entities)
		got := glpiFilterEntities(accessible, entities)
		if len(got) != 0 {
			t.Fatalf("got %#v, want empty", got)
		}
	})
}
