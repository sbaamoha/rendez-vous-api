package seeds

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/sba/rendez-vous-api/internal/features/locations"
	"gorm.io/gorm"
)

type communeJSON struct {
	WilayaCode string `json:"wilaya_code"`
	NameFr     string `json:"name_fr"`
	NameAr     string `json:"name_ar"`
}

func SeedCommunes(db *gorm.DB, dataPath string) error {
	var total int64
	db.Model(&locations.Commune{}).Count(&total)
	if total > 0 {
		return nil
	}

	raw, err := os.ReadFile(dataPath)
	if err != nil {
		return fmt.Errorf("read communes.json: %w", err)
	}

	var items []communeJSON
	if err := json.Unmarshal(raw, &items); err != nil {
		return fmt.Errorf("parse communes.json: %w", err)
	}

	// Build wilaya code → ID map
	var wilayas []locations.Wilaya
	if err := db.Find(&wilayas).Error; err != nil {
		return fmt.Errorf("load wilayas: %w", err)
	}
	codeToID := make(map[string]uint, len(wilayas))
	for _, w := range wilayas {
		codeToID[w.Code] = w.ID
	}

	for _, c := range items {
		wID, ok := codeToID[c.WilayaCode]
		if !ok {
			continue
		}
		if err := db.Create(&locations.Commune{
			Name:     c.NameFr,
			NameAr:   c.NameAr,
			WilayaID: wID,
		}).Error; err != nil {
			return fmt.Errorf("commune %q: %w", c.NameFr, err)
		}
	}
	return nil
}
