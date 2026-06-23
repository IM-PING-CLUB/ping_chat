package repo

import (
	"gorm.io/gorm"

	"ping_chat/domain/po"
	"ping_chat/pkg/common/xpostgres"
	"ping_chat/pkg/entity"
)

type UserRepository interface {
	Create(user *po.User) (err error)
	TxCreate(tx *gorm.DB, user *po.User) (err error)
	UserInfo(q *entity.PostgresQuery) (user *po.User, err error)
	UserList(q *entity.PostgresQuery) (list []*po.User, err error)
	TxUserList(tx *gorm.DB, q *entity.PostgresQuery) (list []*po.User, err error)
	Exists(q *entity.PostgresQuery, excludeID string) (exists bool, err error)
	TxExists(tx *gorm.DB, q *entity.PostgresQuery, excludeID string) (exists bool, err error)
	UpdateUser(u *entity.PostgresUpdate) (err error)
	TxUpdateUser(tx *gorm.DB, u *entity.PostgresUpdate) (err error)
	Delete(q *entity.PostgresQuery) (err error)
	TxDelete(tx *gorm.DB, q *entity.PostgresQuery) (err error)
	QueryUser(q *entity.PostgresQuery, dist interface{}) (err error)
}

type userRepository struct {
}

func NewUserRepository() UserRepository {
	return &userRepository{}
}

func (r *userRepository) Create(user *po.User) (err error) {
	db := xpostgres.GetWriteDB()
	err = db.Create(user).Error
	return
}

func (r *userRepository) TxCreate(tx *gorm.DB, user *po.User) (err error) {
	err = tx.Create(user).Error
	return
}

func (r *userRepository) UserInfo(q *entity.PostgresQuery) (user *po.User, err error) {
	user = new(po.User)
	db := xpostgres.GetReadDB()
	err = db.Where(q.Query, q.Args...).Find(user).Error
	return
}

func (r *userRepository) UserList(q *entity.PostgresQuery) (list []*po.User, err error) {
	list = make([]*po.User, 0)
	db := xpostgres.GetReadDB()
	err = db.Where(q.Query, q.Args...).Find(&list).Error
	return
}

func (r *userRepository) TxUserList(tx *gorm.DB, q *entity.PostgresQuery) (list []*po.User, err error) {
	list = make([]*po.User, 0)
	err = tx.Where(q.Query, q.Args...).Find(&list).Error
	return
}

func (r *userRepository) Exists(q *entity.PostgresQuery, excludeID string) (exists bool, err error) {
	var (
		user = new(po.User)
		db   = xpostgres.GetReadDB()
	)
	err = db.Select("id").Where(q.Query, q.Args...).Find(user).Error
	if err == gorm.ErrRecordNotFound {
		err = nil
	}
	if user.ID != "" && user.ID != excludeID {
		exists = true
	}
	return
}

func (r *userRepository) TxExists(tx *gorm.DB, q *entity.PostgresQuery, excludeID string) (exists bool, err error) {
	var (
		user = new(po.User)
	)
	err = tx.Select("id").Where(q.Query, q.Args...).Find(user).Error
	if err == gorm.ErrRecordNotFound {
		err = nil
	}
	if user.ID != "" && user.ID != excludeID {
		exists = true
	}
	return
}

func (r *userRepository) UpdateUser(u *entity.PostgresUpdate) (err error) {
	db := xpostgres.GetWriteDB()
	err = db.Model(po.User{}).Where(u.Query, u.Args...).Updates(u.Values).Error
	return
}

func (r *userRepository) TxUpdateUser(tx *gorm.DB, u *entity.PostgresUpdate) (err error) {
	err = tx.Model(po.User{}).Where(u.Query, u.Args...).Updates(u.Values).Error
	return
}

func (r *userRepository) Delete(q *entity.PostgresQuery) (err error) {
	q.Model = new(po.User)
	db := xpostgres.GetWriteDB()
	err = q.Delete(db)
	return
}

func (r *userRepository) TxDelete(tx *gorm.DB, q *entity.PostgresQuery) (err error) {
	err = tx.Model(po.User{}).Where(q.Query, q.Args...).Update(entity.PostgresDeleted()).Error
	return
}

func (r *userRepository) QueryUser(q *entity.PostgresQuery, dist interface{}) (err error) {
	q.Model = new(po.User)
	db := xpostgres.GetReadDB()
	err = q.Find(db, dist)
	return
}
