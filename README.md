# gocrud-leveldb

基于 `github.com/syndtr/goleveldb/leveldb` 实现一套 `gocrud` Driver：通过注册 Execute（条件/排序/分页/写入/删除）并提供 LevelDB Table，使 `gocrud` 的 `SearchBody/FormBody/EditorBody/RemoveBody` 可以直接驱动 LevelDB。

## 安装

```bash
go get github.com/kordar/gocrud-leveldb@latest
```

## 初始化

```go
gocrud_leveldb.InitExec()
```

## 连接 LevelDB

```go
db, err := leveldb.OpenFile("path/to/db", nil)
if err != nil {
    panic(err)
}
defer db.Close()
```

## Table（LevelTable）

本库提供 `LevelTable` 作为 `gocrud` 的“db”载体（实现了 `Table` 接口）。

- 数据存储方式：使用 key 前缀分表，key 形式为 `tableName:<primaryKey>`
- value：存储为 JSON（`json.Marshal` / `json.Unmarshal`）
- 过滤：遍历前缀子集并在内存中做条件过滤
- 排序/分页：在内存中排序与切片

创建 Table：

```go
tbl := gocrud_leveldb.NewLevelTable(db, "demo", "name")
table := &tbl
```

`NewLevelTable(db, name, id...)` 的 `id...` 用来生成主键：

- 会从对象的 `json` tag 对应字段拼接（用 `-` 连接）
- 若主键为空，则使用 UUID 作为主键

## 快速使用

### Create / Save

```go
type Demo struct {
    Name string `json:"name"`
    Age  int64  `json:"age"`
}

gocrud_leveldb.InitExec()

formBody := gocrud.NewFormBody("leveldb", context.Background())
formBody.Object = map[string]interface{}{
    "name": "tom",
    "age":  82,
}

form := gocrud_leveldb.NewLevelFormBody(formBody)
model := Demo{}
_, _ = form.Create(&model, table, nil)
```

### Query / Paginate

```go
searchBody := gocrud.NewSearchBody("leveldb", context.Background())
searchBody.Page = 1
searchBody.PageSize = 10
searchBody.Conditions = []gocrud.Condition{
    {Key: "name", Type: "EQ", Value: "tom"},
}
searchBody.Sorts = []gocrud.Sort{
    {Key: "age", Type: "DESC"},
}

search := gocrud_leveldb.NewLevelSearchBody(searchBody)
tx, _ := search.LevelPaginate(table, nil)

list := make([]Demo, 0)
tx.Find(&list)
```

## 支持的 Condition.Type

- 比较：`EQ` `NEQ` `LT` `LE` `GT` `GE`
- 集合：`IN` `NOTIN`
- 模糊：`LIKE` `NOTLIKE` `LIKELEFT` `LIKERIGHT`
- 区间：`BETWEEN` `NOTBETWEEN`
- 空值：`ISNULL` `ISNOTNULL`
- 排序：`ASC` `DESC`
- 分页：`SearchBody.Page` 从 1 开始，内部换算 `offset=(page-1)*pageSize` 与 `limit=pageSize`

## 测试（可选）

测试需要指定 LevelDB 目录（会在该目录下创建子目录）：

```bash
set GOCRUD_LEVELDB_PATH=D:\temp
```
