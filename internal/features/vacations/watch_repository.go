package vacations

func (r *Repository) CreateWatch(w *VacationWatch) error {
	return r.db.Create(w).Error
}

func (r *Repository) DeleteWatch(patientID, doctorID uint) error {
	res := r.db.Where("patient_id = ? AND doctor_id = ?", patientID, doctorID).Delete(&VacationWatch{})
	if res.Error != nil {
		return res.Error
	}
	return nil
}

func (r *Repository) HasWatch(patientID, doctorID uint) (bool, error) {
	var count int64
	err := r.db.Model(&VacationWatch{}).
		Where("patient_id = ? AND doctor_id = ?", patientID, doctorID).
		Count(&count).Error
	return count > 0, err
}

func (r *Repository) ListWatchDoctorIDs() ([]uint, error) {
	var ids []uint
	err := r.db.Model(&VacationWatch{}).Distinct("doctor_id").Pluck("doctor_id", &ids).Error
	return ids, err
}

func (r *Repository) ListWatchersForDoctor(doctorID uint) ([]VacationWatch, error) {
	var items []VacationWatch
	err := r.db.Where("doctor_id = ?", doctorID).Find(&items).Error
	return items, err
}

func (r *Repository) DeleteWatchesForDoctor(doctorID uint) error {
	return r.db.Where("doctor_id = ?", doctorID).Delete(&VacationWatch{}).Error
}
