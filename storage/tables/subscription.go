package tables

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Subscription defines about database schema such as column name, type and the others for subscription table
type Subscription struct {
	ID                        string         `gorm:"not null;primary_key;type:varchar(36)"`
	TopicID                   string         `gorm:"not null;uniqueindex:tpe;type:varchar(36)"`
	Protocol                  string         `gorm:"not null;uniqueindex:tpe;type:varchar(64)"`
	Endpoint                  string         `gorm:"not null;uniqueindex:tpe;type:varchar(512)"`
	FilterPolicy              datatypes.JSON `gorm:"check:json_valid(filter_policy);default:'{}'"`
	DeliveryPolicy            datatypes.JSON `gorm:"check:json_valid(delivery_policy);default:'{}'"`
	RedrivePolicy             datatypes.JSON `gorm:"check:json_valid(redrive_policy);default:'{}'"`
	RawMessageDelivery        *bool          `gorm:"not null;type:TINYINT(1);default:0"`
	Pending                   bool           `gorm:"not null;type:TINYINT(1);default:0"`
	Deleted                   bool           `gorm:"not null;type:TINYINT(1);default:0"`
	Confirmed                 bool           `gorm:"not null;type:TINYINT(1);default:0"`
	AuthenticateOnUnsubscribe bool           `gorm:"not null;type:TINYINT(1);default:0"`
	Creator                   string         `gorm:"not null;type:varchar(64)"`
	CreatedAt                 time.Time      `gorm:"not null;type:timestamp;default:CURRENT_TIMESTAMP"`
	UpdatedAt                 time.Time      `gorm:"not null;type:timestamp;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"`
	_                         struct{}
}

// BeforeCreate ...
func (s *Subscription) BeforeCreate(tx *gorm.DB) (err error) {
	if s.ID == "" {
		for {
			s.ID = uuid.Must(uuid.NewRandom()).String()
			var count int64
			if err = tx.Model(&Subscription{}).Where("id = ?", s.ID).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				break
			}
		}
	}
	return nil
}
