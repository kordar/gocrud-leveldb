package gocrud_leveldb

import "github.com/kordar/gocrud"

type LevelSearchBody struct {
	*gocrud.SearchBody
}

func NewLevelSearchBody(body gocrud.SearchBody) LevelSearchBody {
	return LevelSearchBody{SearchBody: &body}
}

func (search *LevelSearchBody) LevelQuery(db interface{}, parallel map[string]string) Table {
	out := search.Query(db, parallel)
	if t, ok := out.(Table); ok {
		return t
	}
	if t, ok := db.(Table); ok {
		return t
	}
	return nil
}

func (search *LevelSearchBody) LevelPaginate(db interface{}, parallel map[string]string) (Table, error) {
	tx, err := search.Paginate(db, parallel)
	if tx == nil {
		return nil, err
	}
	if t, ok := tx.(Table); ok {
		return t, err
	}
	if t, ok := db.(Table); ok {
		return t, err
	}
	return nil, err
}

func (search *LevelSearchBody) LevelQueryCustom(f func(search *gocrud.SearchBody) interface{}) Table {
	out := search.QueryCustom(f)
	if t, ok := out.(Table); ok {
		return t
	}
	return nil
}

type LevelEditorBody struct {
	*gocrud.EditorBody
}

func NewLevelEditorBody(body gocrud.EditorBody) LevelEditorBody {
	return LevelEditorBody{EditorBody: &body}
}

func (form *LevelEditorBody) LevelQuery(db interface{}, parallel map[string]string) Table {
	out := form.Query(db, parallel)
	if t, ok := out.(Table); ok {
		return t
	}
	if t, ok := db.(Table); ok {
		return t
	}
	return nil
}

func (form *LevelEditorBody) LevelQuerySafe(db interface{}, parallel map[string]string) (Table, error) {
	tx, err := form.QuerySafe(db, parallel)
	if tx == nil {
		return nil, err
	}
	if t, ok := tx.(Table); ok {
		return t, err
	}
	return nil, err
}

func (form *LevelEditorBody) LevelQueryCustom(f func(body *gocrud.EditorBody) interface{}) Table {
	out := form.QueryCustom(f)
	if t, ok := out.(Table); ok {
		return t
	}
	return nil
}

type LevelRemoveBody struct {
	*gocrud.RemoveBody
}

func NewLevelRemoveBody(body gocrud.RemoveBody) LevelRemoveBody {
	return LevelRemoveBody{RemoveBody: &body}
}

func (remove *LevelRemoveBody) LevelQuerySafe(db interface{}, parallel map[string]string) (Table, error) {
	tx, err := remove.QuerySafe(db, parallel)
	if tx == nil {
		return nil, err
	}
	if t, ok := tx.(Table); ok {
		return t, err
	}
	return nil, err
}

func (remove *LevelRemoveBody) LevelQuery(db interface{}, parallel map[string]string) Table {
	out := remove.Query(db, parallel)
	if t, ok := out.(Table); ok {
		return t
	}
	if t, ok := db.(Table); ok {
		return t
	}
	return nil
}

func (remove *LevelRemoveBody) LevelQueryCustom(f func(body *gocrud.RemoveBody) interface{}) Table {
	out := remove.QueryCustom(f)
	if t, ok := out.(Table); ok {
		return t
	}
	return nil
}

type LevelFormBody struct {
	*gocrud.FormBody
}

func NewLevelFormBody(body gocrud.FormBody) LevelFormBody {
	return LevelFormBody{FormBody: &body}
}

func (form *LevelFormBody) LevelQuery(db interface{}, parallel map[string]string) Table {
	out := form.Query(db, parallel)
	if t, ok := out.(Table); ok {
		return t
	}
	if t, ok := db.(Table); ok {
		return t
	}
	return nil
}

func (form *LevelFormBody) LevelQuerySafe(db interface{}, parallel map[string]string) (Table, error) {
	tx, err := form.QuerySafe(db, parallel)
	if tx == nil {
		return nil, err
	}
	if t, ok := tx.(Table); ok {
		return t, err
	}
	return nil, err
}

func (form *LevelFormBody) LevelQueryCustom(f func(body *gocrud.FormBody) interface{}) Table {
	out := form.QueryCustom(f)
	if t, ok := out.(Table); ok {
		return t
	}
	return nil
}
