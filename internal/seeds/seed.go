package seeds

import (
	"log"
	"path/filepath"
	"runtime"

	"gorm.io/gorm"
)

func RunSeeds(db *gorm.DB, env string) {
	_, file, _, _ := runtime.Caller(0)
	dataDir := filepath.Join(filepath.Dir(file), "data")

	run("wilayas", func() error { return SeedWilayas(db, filepath.Join(dataDir, "wilayas.json")) })
	run("communes", func() error { return SeedCommunes(db, filepath.Join(dataDir, "communes.json")) })
	run("specialties", func() error { return SeedSpecialties(db) })
	run("subscription_plans", func() error { return SeedSubscriptionPlans(db) })

	if env == "development" {
		run("demo_data", func() error { return SeedDemoData(db) })
	}
}

func run(name string, fn func() error) {
	log.Printf("[seed] running %s ...", name)
	if err := fn(); err != nil {
		log.Fatalf("[seed] %s failed: %v", name, err)
	}
	log.Printf("[seed] %s done", name)
}
