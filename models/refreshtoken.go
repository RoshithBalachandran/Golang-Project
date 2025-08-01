package models

//refresh token struct
type RefreshToken struct {
	ID     uint   `gorm:"primaryKey"`
	UserID uint
	Token  string `gorm:"unique"`
}
