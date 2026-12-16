// Package store 提供基于 GORM 的 api.Storer 实现：每个集合一张表，ID 为 UUID 字符串主键。
// 集合约定与 api 层一致（auth/users、auth/roles、auth/verification_codes、auth/personal_tokens）。
package store

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/quanttide/qtcloud-auth/internal/model"
)

// 集合名（与 api 层 Storer 约定一致）。
const (
	ColUsers  = "auth/users"
	ColRoles  = "auth/roles"
	ColCodes  = "auth/verification_codes"
	ColTokens = "auth/personal_tokens"
	// ColDeviceCodes 设备授权（RFC 8628）的一次申请。
	ColDeviceCodes = "auth/device_codes"
	// ColLoginLocks 密码登录失败锁定记账。
	ColLoginLocks = "auth/login_locks"
)

// Store 是 api.Storer 的 GORM 实现。
type Store struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

// List 返回集合全部记录（JSON 数组），按创建时间排序。
func (s *Store) List(collection string) ([]byte, error) {
	switch collection {
	case ColUsers:
		var items []model.User
		if err := s.db.Order("created_at, id").Find(&items).Error; err != nil {
			return nil, err
		}
		return json.Marshal(items)
	case ColRoles:
		var items []model.Role
		if err := s.db.Order("id").Find(&items).Error; err != nil {
			return nil, err
		}
		return json.Marshal(items)
	case ColCodes:
		var items []model.VerificationCode
		if err := s.db.Order("created_at, id").Find(&items).Error; err != nil {
			return nil, err
		}
		return json.Marshal(items)
	case ColTokens:
		var items []model.PersonalToken
		if err := s.db.Order("created_at, id").Find(&items).Error; err != nil {
			return nil, err
		}
		return json.Marshal(items)
	case ColDeviceCodes:
		var items []model.DeviceCode
		if err := s.db.Order("created_at, id").Find(&items).Error; err != nil {
			return nil, err
		}
		return json.Marshal(items)
	case ColLoginLocks:
		var items []model.LoginLock
		if err := s.db.Order("id").Find(&items).Error; err != nil {
			return nil, err
		}
		return json.Marshal(items)
	default:
		return nil, fmt.Errorf("store: unknown collection %q", collection)
	}
}

// Create 插入一条记录并返回其 ID（data 未携带 ID 时自动生成 UUID）。
func (s *Store) Create(collection string, data []byte) (string, error) {
	switch collection {
	case ColUsers:
		var u model.User
		if err := json.Unmarshal(data, &u); err != nil {
			return "", err
		}
		if u.ID == "" {
			u.ID = uuid.New().String()
		}
		if err := s.db.Create(&u).Error; err != nil {
			return "", err
		}
		return u.ID, nil
	case ColRoles:
		var r model.Role
		if err := json.Unmarshal(data, &r); err != nil {
			return "", err
		}
		if r.ID == "" {
			r.ID = uuid.New().String()
		}
		if err := s.db.Create(&r).Error; err != nil {
			return "", err
		}
		return r.ID, nil
	case ColCodes:
		var vc model.VerificationCode
		if err := json.Unmarshal(data, &vc); err != nil {
			return "", err
		}
		if vc.ID == "" {
			vc.ID = uuid.New().String()
		}
		if err := s.db.Create(&vc).Error; err != nil {
			return "", err
		}
		return vc.ID, nil
	case ColTokens:
		var pt model.PersonalToken
		if err := json.Unmarshal(data, &pt); err != nil {
			return "", err
		}
		if pt.ID == "" {
			pt.ID = uuid.New().String()
		}
		if err := s.db.Create(&pt).Error; err != nil {
			return "", err
		}
		return pt.ID, nil
	case ColDeviceCodes:
		var dc model.DeviceCode
		if err := json.Unmarshal(data, &dc); err != nil {
			return "", err
		}
		if dc.ID == "" {
			dc.ID = uuid.New().String()
		}
		if err := s.db.Create(&dc).Error; err != nil {
			return "", err
		}
		return dc.ID, nil
	case ColLoginLocks:
		var lk model.LoginLock
		if err := json.Unmarshal(data, &lk); err != nil {
			return "", err
		}
		if lk.ID == "" {
			lk.ID = uuid.New().String()
		}
		if err := s.db.Create(&lk).Error; err != nil {
			return "", err
		}
		return lk.ID, nil
	default:
		return "", fmt.Errorf("store: unknown collection %q", collection)
	}
}

// Get 按 ID 返回单条记录（JSON）。
func (s *Store) Get(collection string, id string) ([]byte, error) {
	switch collection {
	case ColUsers:
		var u model.User
		if err := s.db.First(&u, "id = ?", id).Error; err != nil {
			return nil, err
		}
		return json.Marshal(u)
	case ColRoles:
		var r model.Role
		if err := s.db.First(&r, "id = ?", id).Error; err != nil {
			return nil, err
		}
		return json.Marshal(r)
	case ColCodes:
		var vc model.VerificationCode
		if err := s.db.First(&vc, "id = ?", id).Error; err != nil {
			return nil, err
		}
		return json.Marshal(vc)
	case ColTokens:
		var pt model.PersonalToken
		if err := s.db.First(&pt, "id = ?", id).Error; err != nil {
			return nil, err
		}
		return json.Marshal(pt)
	case ColDeviceCodes:
		var dc model.DeviceCode
		if err := s.db.First(&dc, "id = ?", id).Error; err != nil {
			return nil, err
		}
		return json.Marshal(dc)
	case ColLoginLocks:
		var lk model.LoginLock
		if err := s.db.First(&lk, "id = ?", id).Error; err != nil {
			return nil, err
		}
		return json.Marshal(lk)
	default:
		return nil, fmt.Errorf("store: unknown collection %q", collection)
	}
}

// Update 按 ID 覆盖整条记录（data 未携带 ID 时使用参数 id）。
func (s *Store) Update(collection string, id string, data []byte) error {
	switch collection {
	case ColUsers:
		var u model.User
		if err := json.Unmarshal(data, &u); err != nil {
			return err
		}
		if u.ID == "" {
			u.ID = id
		}
		return s.db.Save(&u).Error
	case ColRoles:
		var r model.Role
		if err := json.Unmarshal(data, &r); err != nil {
			return err
		}
		if r.ID == "" {
			r.ID = id
		}
		return s.db.Save(&r).Error
	case ColCodes:
		var vc model.VerificationCode
		if err := json.Unmarshal(data, &vc); err != nil {
			return err
		}
		if vc.ID == "" {
			vc.ID = id
		}
		return s.db.Save(&vc).Error
	case ColTokens:
		var pt model.PersonalToken
		if err := json.Unmarshal(data, &pt); err != nil {
			return err
		}
		if pt.ID == "" {
			pt.ID = id
		}
		return s.db.Save(&pt).Error
	case ColDeviceCodes:
		var dc model.DeviceCode
		if err := json.Unmarshal(data, &dc); err != nil {
			return err
		}
		if dc.ID == "" {
			dc.ID = id
		}
		return s.db.Save(&dc).Error
	case ColLoginLocks:
		var lk model.LoginLock
		if err := json.Unmarshal(data, &lk); err != nil {
			return err
		}
		if lk.ID == "" {
			lk.ID = id
		}
		return s.db.Save(&lk).Error
	default:
		return fmt.Errorf("store: unknown collection %q", collection)
	}
}

// Delete 按 ID 删除一条记录。
func (s *Store) Delete(collection string, id string) error {
	switch collection {
	case ColUsers:
		return s.db.Delete(&model.User{}, "id = ?", id).Error
	case ColRoles:
		return s.db.Delete(&model.Role{}, "id = ?", id).Error
	case ColCodes:
		return s.db.Delete(&model.VerificationCode{}, "id = ?", id).Error
	case ColTokens:
		return s.db.Delete(&model.PersonalToken{}, "id = ?", id).Error
	case ColDeviceCodes:
		return s.db.Delete(&model.DeviceCode{}, "id = ?", id).Error
	case ColLoginLocks:
		return s.db.Delete(&model.LoginLock{}, "id = ?", id).Error
	default:
		return fmt.Errorf("store: unknown collection %q", collection)
	}
}

// FindDeviceCodeByUserCode 按短码直查设备授权记录（短码重复即视为不存在）。
func (s *Store) FindDeviceCodeByUserCode(userCode string) ([]byte, error) {
	var dc model.DeviceCode
	if err := s.db.First(&dc, "user_code = ?", userCode).Error; err != nil {
		return nil, err
	}
	return json.Marshal(dc)
}

// FindPersonalToken 按哈希直查单条令牌（哈希列有唯一索引：一次索引查询，不拉全表）。
// 不存在返回 gorm.ErrRecordNotFound。
func (s *Store) FindPersonalToken(hash string) ([]byte, error) {
	var pt model.PersonalToken
	if err := s.db.First(&pt, "hash = ?", hash).Error; err != nil {
		return nil, err
	}
	return json.Marshal(pt)
}
