package models

type UploadType struct {
	ID   uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name string `gorm:"size:100;unique;not null" json:"name"`

	// Relations
	//ImgUploads []ImgUpload `gorm:"foreignKey:UploadTypeID"`
}
