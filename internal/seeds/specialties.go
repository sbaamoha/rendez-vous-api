package seeds

import (
	"fmt"

	"github.com/sba/rendez-vous-api/internal/features/specialties"
	"gorm.io/gorm"
)

type specialtySeed struct {
	NameFr string
	NameAr string 
}

var specialtyData = []specialtySeed{
	{"Generaliste", "طب عام"},
	{"Cardiologie", "امراض القلب"},
	{"Pediatrie", "طب الاطفال"},
	{"Dermatologie", "الامراض الجلدية"},
	{"Gynecologie obstetrique", "طب النساء والتوليد"},
	{"Ophtalmologie", "طب العيون"},
	{"ORL", "طب الانف والاذن والحنجرة"},
	{"Medecine dentaire", "طب الاسنان"},
	{"Orthodontie", "تقويم الاسنان"},
	{"Chirurgie generale", "جراحة عامة"},
	{"Orthopedie", "جراحة العظام"},
	{"Neurologie", "طب الاعصاب"},
	{"Neurochirurgie", "جراحة الاعصاب"},
	{"Psychiatrie", "الطب النفسي"},
	{"Psychologie clinique", "علم النفس العيادي"},
	{"Gastro-enterologie", "امراض الجهاز الهضمي"},
	{"Nephrologie", "امراض الكلى"},
	{"Urologie", "امراض المسالك البولية"},
	{"Pneumologie", "امراض الرئة"},
	{"Endocrinologie diabetologie", "امراض الغدد والسكري"},
	{"Hematologie", "امراض الدم"},
	{"Rhumatologie", "امراض الروماتيزم"},
	{"Medecine interne", "الطب الباطني"},
	{"Allergologie", "امراض الحساسية"},
	{"Radiologie", "الاشعة والتصوير الطبي"},
	{"Biologie medicale", "التحاليل الطبية"},
	{"Kinesitherapie", "العلاج الطبيعي"},
	{"Nutrition", "التغذية"},
	{"Oncologie", "طب الاورام"},
	{"Anesthesie reanimation", "طب التخدير والانعاش"},
	{"Cardiologie pediatrique", "طب القلب عند الاطفال"},
	{"Neonatologie", "طب حديثي الولادة"},
	{"Geriatrie", "طب الشيخوخة"},
	{"Medecine du travail", "طب العمل"},
	{"Medecine d urgence", "طب الطوارئ"},
	{"Medecine du sport", "الطب الرياضي"},
	{"Infectiologie", "طب الامراض المعدية"},
}

func SeedSpecialties(db *gorm.DB) error {
	// Full replace if count doesn't match expected
	var count int64
	db.Model(&specialties.Specialty{}).Count(&count)
	if count != int64(len(specialtyData)) {
		db.Exec("DELETE FROM specialties")
	}

	for _, s := range specialtyData {
		var existing specialties.Specialty
		if db.Where("name = ?", s.NameFr).First(&existing).Error == nil {
			if existing.NameAr == "" {
				db.Model(&existing).Update("name_ar", s.NameAr)
			}
			continue
		}
		if err := db.Create(&specialties.Specialty{
			Name:   s.NameFr,
			NameAr: s.NameAr,
		}).Error; err != nil {
			return fmt.Errorf("specialty %q: %w", s.NameFr, err)
		}
	}
	return nil
}
