package doctors

import (
	"strings"

	"gorm.io/gorm"
)

func (r *Repository) FindSkillsByDoctorID(doctorID uint) ([]DoctorSkill, error) {
	var items []DoctorSkill
	err := r.db.Where("doctor_id = ?", doctorID).Order("id ASC").Find(&items).Error
	return items, err
}

func (r *Repository) FindServicesByDoctorID(doctorID uint) ([]DoctorService, error) {
	var items []DoctorService
	err := r.db.Where("doctor_id = ?", doctorID).Order("id ASC").Find(&items).Error
	return items, err
}

func (r *Repository) ReplaceCatalog(doctorID uint, skills []string, services []CatalogServiceInput) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("doctor_id = ?", doctorID).Delete(&DoctorSkill{}).Error; err != nil {
			return err
		}
		if err := tx.Where("doctor_id = ?", doctorID).Delete(&DoctorService{}).Error; err != nil {
			return err
		}
		for _, name := range skills {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			if err := tx.Create(&DoctorSkill{DoctorID: doctorID, Name: name}).Error; err != nil {
				return err
			}
		}
		for _, svc := range services {
			name := strings.TrimSpace(svc.Name)
			if name == "" {
				continue
			}
			if err := tx.Create(&DoctorService{DoctorID: doctorID, Name: name, Price: svc.Price}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
