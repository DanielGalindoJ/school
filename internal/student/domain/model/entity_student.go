package domain

import "time"

type Student struct {
	StudentId   string    `json:"student_id,omitempty" `
	StudentCode string    `json:"student_code,omitempty" `
	Nombres     string    `json:"nombres,omitempty"`
	Apellidos   string    `json:"apellidos,omitempty"`
	Age         time.Time `json:"age,omitempty" valid:"rfc3339WithoutZone~ERR_IS_NOT_VALID_FORMAT"`
	Correo      string    `json:"correo,omitempty"`
}
