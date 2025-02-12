package tables

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Topic defines about database schema such as column name, type and the others for topic table
type Topic struct {
	ID             string         `gorm:"not null;primary_key;type:varchar(36)"`
	Name           string         `gorm:"not null;uniqueindex:np;type:varchar(64)"`
	Creator        string         `gorm:"not null;type:varchar(64)"`
	ProjectID      string         `gorm:"not null;uniqueindex:np;type:varchar(64)"`
	Tag            datatypes.JSON `gorm:"check:json_valid(tag);default:'{}'"`
	KmsMasterKeyID *string        `gorm:"type:text"`
	DisplayName    *string        `gorm:"type:varchar(255)"`
	DeliveryPolicy datatypes.JSON `gorm:"check:json_valid(delivery_policy);default:'{}'"`
	Policy         datatypes.JSON `gorm:"check:json_valid(policy);default:'{}'"`
	Certificate    string         `gorm:"not null;type:text"`
	PrivateKey     string         `gorm:"not null;type:text"`
	CreatedAt      time.Time      `gorm:"not null;type:timestamp;default:CURRENT_TIMESTAMP"`
	UpdatedAt      time.Time      `gorm:"not null;type:timestamp;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"`
	_              struct{}
}

// BeforeCreate ...
func (t *Topic) BeforeCreate(tx *gorm.DB) (err error) {
	if t.ID == "" {
		for {
			t.ID = uuid.Must(uuid.NewRandom()).String()
			var count int64
			if err = tx.Model(&Topic{}).Where("id = ?", t.ID).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				break
			}
		}
	}
	return nil
}
