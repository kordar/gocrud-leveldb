package gocrud_leveldb

type Table interface {
	TableName() string
	Find(v interface{}) Table
	FindOne(v interface{}) Table
	Count() int64
	Where(where Where) Table
	Or() Table
	Err() error
	Limit(offset int, limit int) Table
	Sort(key string, value string) Table
	Save(v interface{}) Table
	Updates(data map[string]interface{}) Table
	Delete() Table
}
