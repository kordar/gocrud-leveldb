package gocrud_leveldb

import (
	"encoding/json"
	"reflect"
	"sort"
	"strings"

	"github.com/kordar/goutil"
	"github.com/spf13/cast"
	"github.com/syndtr/goleveldb/leveldb"
	"github.com/syndtr/goleveldb/leveldb/util"
)

type LevelTable struct {
	tableName         string
	db                *leveldb.DB
	condition         []WhereWrapper
	conditionPosition int
	err               error
	id                []string

	offset    int
	limit     int
	sortKey   string
	sortOrder string
}

func NewLevelTable(db *leveldb.DB, name string, id ...string) LevelTable {
	return LevelTable{
		tableName:         name,
		db:                db,
		condition:         []WhereWrapper{NewWhereWrapper()},
		conditionPosition: 0,
		id:                id,
		offset:            0,
		limit:             0,
		sortKey:           "",
		sortOrder:         "",
	}
}

func (h *LevelTable) Or() Table {
	h.condition = append(h.condition, NewWhereWrapper())
	h.conditionPosition = len(h.condition) - 1
	return h
}

func (h *LevelTable) TableName() string {
	return h.tableName
}

func (h *LevelTable) Find(v interface{}) Table {
	if h.db == nil {
		h.err = leveldb.ErrClosed
		return h
	}
	prefix := []byte(h.tableName + ":")
	iter := h.db.NewIterator(util.BytesPrefix(prefix), nil)
	defer iter.Release()

	result := make([]map[string]interface{}, 0)
	for iter.Next() {
		key := string(iter.Key())
		item := map[string]interface{}{}
		if err := json.Unmarshal(iter.Value(), &item); err != nil {
			continue
		}
		if !Conditions(h.condition, item) {
			continue
		}
		item["__pk"] = key
		result = append(result, item)
	}
	if h.err == nil {
		h.err = iter.Error()
	}

	if h.sortKey != "" {
		sort.SliceStable(result, func(i, j int) bool {
			a := result[i][h.sortKey]
			b := result[j][h.sortKey]
			if strings.EqualFold(h.sortOrder, "DESC") {
				return compareValue(a, b) > 0
			}
			return compareValue(a, b) < 0
		})
	}

	if h.offset < 0 {
		h.offset = 0
	}
	if h.limit > 0 {
		start := h.offset
		if start > len(result) {
			start = len(result)
		}
		end := start + h.limit
		if end > len(result) {
			end = len(result)
		}
		result = result[start:end]
	} else if h.offset > 0 {
		start := h.offset
		if start > len(result) {
			start = len(result)
		}
		result = result[start:]
	}

	if v != nil && reflect.ValueOf(v).Kind() == reflect.Ptr {
		bs, err := json.Marshal(result)
		if err != nil {
			h.err = err
		} else if err := json.Unmarshal(bs, v); err != nil {
			h.err = err
		}
	}

	return h
}

func (h *LevelTable) FindOne(v interface{}) Table {
	originOffset, originLimit := h.offset, h.limit
	h.offset, h.limit = 0, 1
	list := make([]map[string]interface{}, 0)
	h.Find(&list)
	h.offset, h.limit = originOffset, originLimit
	if h.err != nil || v == nil {
		return h
	}
	if len(list) == 0 {
		return h
	}
	bs, err := json.Marshal(list[0])
	if err != nil {
		h.err = err
		return h
	}
	if err := json.Unmarshal(bs, v); err != nil {
		h.err = err
		return h
	}
	return h
}

func (h *LevelTable) Err() error {
	return h.err
}

func (h *LevelTable) Count() int64 {
	if h.db == nil {
		h.err = leveldb.ErrClosed
		return 0
	}
	prefix := []byte(h.tableName + ":")
	iter := h.db.NewIterator(util.BytesPrefix(prefix), nil)
	defer iter.Release()

	var count int64 = 0
	for iter.Next() {
		item := map[string]interface{}{}
		if err := json.Unmarshal(iter.Value(), &item); err != nil {
			continue
		}
		if !Conditions(h.condition, item) {
			continue
		}
		count++
	}
	if h.err == nil {
		h.err = iter.Error()
	}
	return count
}

func (h *LevelTable) Where(where Where) Table {
	if len(h.condition) == 0 {
		h.condition = []WhereWrapper{NewWhereWrapper()}
		h.conditionPosition = 0
	}
	if h.conditionPosition < 0 || h.conditionPosition >= len(h.condition) {
		h.conditionPosition = 0
	}
	h.condition[h.conditionPosition].AddWhere(where)
	return h
}

func (h *LevelTable) Limit(offset int, limit int) Table {
	h.offset = offset
	h.limit = limit
	return h
}

func (h *LevelTable) Sort(key string, value string) Table {
	h.sortKey = key
	h.sortOrder = value
	return h
}

func (h *LevelTable) primaryKey(value interface{}) string {
	idValue := GetCacheFieldId(h.tableName, value, h.id)
	if strings.TrimSpace(idValue) == "" {
		return goutil.UUID()
	}
	return idValue
}

func (h *LevelTable) Save(value interface{}) Table {
	if h.db == nil {
		h.err = leveldb.ErrClosed
		return h
	}
	primaryKey := h.primaryKey(value)
	key := h.tableName + ":" + primaryKey
	bs, err := json.Marshal(value)
	if err != nil {
		h.err = err
		return h
	}
	h.err = h.db.Put([]byte(key), bs, nil)
	return h
}

func (h *LevelTable) Updates(data map[string]interface{}) Table {
	if h.db == nil {
		h.err = leveldb.ErrClosed
		return h
	}
	prefix := []byte(h.tableName + ":")
	iter := h.db.NewIterator(util.BytesPrefix(prefix), nil)
	defer iter.Release()

	batch := new(leveldb.Batch)
	for iter.Next() {
		key := append([]byte(nil), iter.Key()...)
		item := map[string]interface{}{}
		if err := json.Unmarshal(iter.Value(), &item); err != nil {
			continue
		}
		if !Conditions(h.condition, item) {
			continue
		}
		for k, v := range data {
			item[k] = v
		}
		bs, err := json.Marshal(item)
		if err != nil {
			h.err = err
			break
		}
		batch.Put(key, bs)
	}
	if h.err == nil {
		h.err = iter.Error()
	}
	if h.err != nil {
		return h
	}
	if batch.Len() == 0 {
		return h
	}
	h.err = h.db.Write(batch, nil)
	return h
}

func (h *LevelTable) Delete() Table {
	if h.db == nil {
		h.err = leveldb.ErrClosed
		return h
	}
	prefix := []byte(h.tableName + ":")
	iter := h.db.NewIterator(util.BytesPrefix(prefix), nil)
	defer iter.Release()

	batch := new(leveldb.Batch)
	for iter.Next() {
		key := append([]byte(nil), iter.Key()...)
		item := map[string]interface{}{}
		if err := json.Unmarshal(iter.Value(), &item); err != nil {
			continue
		}
		if !Conditions(h.condition, item) {
			continue
		}
		batch.Delete(key)
	}
	if h.err == nil {
		h.err = iter.Error()
	}
	if h.err != nil {
		return h
	}
	if batch.Len() == 0 {
		return h
	}
	h.err = h.db.Write(batch, nil)
	return h
}

func compareValue(a interface{}, b interface{}) int {
	af := strings.TrimSpace(cast.ToString(a))
	bf := strings.TrimSpace(cast.ToString(b))
	if af == "" && bf == "" {
		return 0
	}
	if af == "" {
		return -1
	}
	if bf == "" {
		return 1
	}
	ai, aok := castToFloat(a)
	bi, bok := castToFloat(b)
	if aok && bok {
		if ai < bi {
			return -1
		}
		if ai > bi {
			return 1
		}
		return 0
	}
	return strings.Compare(af, bf)
}

func castToFloat(v interface{}) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case float32:
		return float64(t), true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	case int32:
		return float64(t), true
	case uint:
		return float64(t), true
	case uint64:
		return float64(t), true
	case uint32:
		return float64(t), true
	default:
		s := strings.TrimSpace(cast.ToString(v))
		if s == "" {
			return 0, false
		}
		f := cast.ToFloat64(v)
		return f, true
	}
}
