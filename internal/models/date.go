package models

import (
	"fmt"
	"time"
)

// Date представляет обёртку над time.Time для кастомного JSON формата.
type Date struct {
	time.Time
}

// MarshalJSON форматирует дату в формате "YYYY-MM-DD" при сериализации в JSON.
func (d Date) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, d.Format("2006-01-02"))), nil
}
