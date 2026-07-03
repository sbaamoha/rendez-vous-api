package seeds

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/sba/rendez-vous-api/internal/features/locations"
	"gorm.io/gorm"
)

type wilayaJSON struct {
	Code   string `json:"code"`
	NameFr string `json:"name_fr"`
	NameAr string `json:"name_ar"`
}

func SeedWilayas(db *gorm.DB, dataPath string) error {
	raw, err := os.ReadFile(dataPath)
	if err != nil {
		return fmt.Errorf("read wilayas.json: %w", err)
	}

	var items []wilayaJSON
	if err := json.Unmarshal(raw, &items); err != nil {
		return fmt.Errorf("parse wilayas.json: %w", err)
	}

	for _, w := range items {
		var existing locations.Wilaya
		if err := db.Where("code = ?", w.Code).First(&existing).Error; err == nil {
			if existing.NameAr == "" {
				db.Model(&existing).Update("name_ar", w.NameAr)
			}
			continue
		}
		if err := db.Create(&locations.Wilaya{
			Name:   w.NameFr,
			NameAr: w.NameAr,
			Code:   w.Code,
		}).Error; err != nil {
			return fmt.Errorf("wilaya %s: %w", w.Code, err)
		}
	}
	return nil
}
