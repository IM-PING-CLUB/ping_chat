package entity

import (
	"fmt"
	"reflect"
	"time"

	"gorm.io/gorm"
)

type PostgresCreatedAt struct {
	CreatedAt time.Time `gorm:"column:created_at;type:timestamptz;autoCreateTime;NOT NULL" json:"created_at"`
}

type PostgresUpdatedAt struct {
	UpdatedAt time.Time `gorm:"column:updated_at;type:timestamptz;autoUpdateTime;NOT NULL" json:"updated_at"`
}

type PostgresDeletedAt struct {
	DeletedAt *time.Time `gorm:"column:deleted_at;type:timestamptz;default:NULL" json:"deleted_at,omitempty"`
}

// PostgresEntity 是 PostgreSQL 表的基础时间字段。
// 三个字段在数据库中均为 timestamptz，deleted_at 为 NULL 表示未删除。
type PostgresEntity struct {
	CreatedAt time.Time  `gorm:"column:created_at;type:timestamptz;autoCreateTime;NOT NULL" json:"created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at;type:timestamptz;autoUpdateTime;NOT NULL" json:"updated_at"`
	DeletedAt *time.Time `gorm:"column:deleted_at;type:timestamptz;default:NULL" json:"deleted_at,omitempty"`
}

type PostgresTs struct {
	CreatedAt time.Time `gorm:"column:created_at;type:timestamptz;autoCreateTime;NOT NULL" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:timestamptz;autoUpdateTime;NOT NULL" json:"updated_at"`
}

func PostgresDeleted() (column string, value interface{}) {
	now := time.Now()
	return "deleted_at", &now
}

type PostgresQuery struct {
	Model  interface{}
	Fields string
	Query  string
	Args   []interface{}
	Limit  int
	Offset int
	Sort   string
}

func NewPostgresQuery() *PostgresQuery {
	return &PostgresQuery{
		Query: "deleted_at IS NULL",
		Args:  make([]interface{}, 0),
	}
}

func NewPostgresNormalQuery() *PostgresQuery {
	return &PostgresQuery{
		Args: make([]interface{}, 0),
	}
}

func (p *PostgresQuery) andCondition(condition string) {
	if p.Query == "" {
		p.Query = condition
	} else {
		p.Query += " AND " + condition
	}
}

func (p *PostgresQuery) orCondition(condition string) {
	if p.Query == "" {
		p.Query = condition
	} else {
		p.Query += " Or " + condition
	}
}

func (p *PostgresQuery) NotDeleted(alias string) {
	clause := alias + ".deleted_at IS NULL"
	p.andCondition(clause)
}

func (p *PostgresQuery) IsNull(field string) {
	clause := field + " IS NULL"
	p.andCondition(clause)
}

func (p *PostgresQuery) IsNotNull(field string) {
	clause := field + " IS NOT NULL"
	p.andCondition(clause)
}

func (p *PostgresQuery) SetFilter(query string, value ...interface{}) {
	p.andCondition(query)
	p.Args = append(p.Args, value...)
}

func (p *PostgresQuery) SetFilterOr(query string, value ...interface{}) {
	p.orCondition(query)
	p.Args = append(p.Args, value...)
}

func (p *PostgresQuery) Between(field string, begin interface{}, end interface{}) {
	clause := field + " BETWEEN ? AND ?"
	p.andCondition(clause)
	p.Args = append(p.Args, begin)
	p.Args = append(p.Args, end)
}

func (p *PostgresQuery) OpenParen() {
	p.Query += "(1=1"
}

func (p *PostgresQuery) CloseParen() {
	p.Query += ")"
}

func (p *PostgresQuery) SetSort(sort string) {
	p.Sort = sort
}

func (p *PostgresQuery) SetOffset(offset int) {
	p.Offset = offset
}

func (p *PostgresQuery) SetLimit(limit int32) {
	p.Limit = int(limit)
}

func (p *PostgresQuery) AndQuery(query string) {
	p.andCondition(query)
}

func (p *PostgresQuery) OrQuery(query string) {
	p.orCondition(query)
}

func (p *PostgresQuery) SetLink(link string) {
	p.Query += fmt.Sprintf(" %s ", link)
}

func (p *PostgresQuery) AppendArg(value interface{}) {
	p.Args = append(p.Args, value)
}

func (p *PostgresQuery) Reset() {
	p.Model = nil
	p.Fields = ""
	p.Query = "deleted_at IS NULL"
	p.Args = make([]interface{}, 0)
	p.Sort = ""
	p.Limit = 0
	p.Offset = 0
}

func (p *PostgresQuery) Normal() {
	p.Model = nil
	p.Fields = ""
	p.Query = ""
	p.Args = make([]interface{}, 0)
	p.Sort = ""
	p.Limit = 0
	p.Offset = 0
}

func (p *PostgresQuery) Find(db *gorm.DB, dist interface{}) (err error) {
	err = db.Model(p.Model).Select(p.Fields).Where(p.Query, p.Args...).Find(dist).Error
	return
}

func (p *PostgresQuery) Finds(db *gorm.DB, model any) (dest any, err error) {
	var (
		typ        = reflect.TypeOf(model)
		sliceType  = reflect.SliceOf(typ)
		sliceValue = reflect.New(sliceType).Elem()
	)
	dest = sliceValue.Interface()
	err = db.Model(p.Model).Select(p.Fields).Where(p.Query, p.Args...).Find(dest).Error
	return
}

func (p *PostgresQuery) Delete(db *gorm.DB) (err error) {
	return db.Model(p.Model).Where(p.Query, p.Args...).Update(PostgresDeleted()).Error
}

func (p *PostgresQuery) SetConditions(obj any) {
	t := reflect.TypeOf(obj)
	v := reflect.ValueOf(obj)
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i).Interface()
		tag := field.Tag.Get("where")
		if tag != "" {
			p.SetFilter(tag+"=?", value)
		}
	}
}

type PostgresUpdate struct {
	Query  string
	Args   []interface{}
	Values map[string]interface{}
}

func NewPostgresUpdate() *PostgresUpdate {
	return &PostgresUpdate{
		Query:  "deleted_at IS NULL",
		Args:   make([]interface{}, 0),
		Values: make(map[string]interface{}),
	}
}

func (p *PostgresUpdate) andCondition(condition string) {
	if p.Query == "" {
		p.Query = condition
	} else {
		p.Query += " AND " + condition
	}
}

func (p *PostgresUpdate) orCondition(condition string) {
	if p.Query == "" {
		p.Query = condition
	} else {
		p.Query += " Or " + condition
	}
}

func (p *PostgresUpdate) Set(key string, value interface{}) {
	p.Values[key] = value
}

func (p *PostgresUpdate) SetFilter(query string, value ...interface{}) {
	p.andCondition(query)
	p.Args = append(p.Args, value...)
}

func (p *PostgresUpdate) AndQuery(query string) {
	p.andCondition(query)
}

func (p *PostgresUpdate) AppendArg(value interface{}) {
	p.Args = append(p.Args, value)
}

func (p *PostgresUpdate) Reset() {
	p.Query = "deleted_at IS NULL"
	p.Args = make([]interface{}, 0)
	p.Values = make(map[string]interface{})
}

func (p *PostgresUpdate) Normal() {
	p.Query = ""
	p.Args = make([]interface{}, 0)
	p.Values = make(map[string]interface{})
}

func (p *PostgresUpdate) Updates(db *gorm.DB, model interface{}) *gorm.DB {
	return db.Model(model).Where(p.Query, p.Args...).Updates(p.Values)
}

func (p *PostgresUpdate) Delete(db *gorm.DB, model interface{}) *gorm.DB {
	return db.Model(model).Where(p.Query, p.Args...).Update(PostgresDeleted())
}

func (p *PostgresUpdate) SetConditionsAndValues(obj any) {
	t := reflect.TypeOf(obj)
	v := reflect.ValueOf(obj)
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i).Interface()
		tag := field.Tag.Get("where")
		if tag != "" {
			p.SetFilter(tag+"=?", value)
		}
		tag = field.Tag.Get("update")
		if tag != "" {
			p.Set(tag, value)
		}
	}
}
