package notifier

import "strings"

type localizedCopy struct {
	Title string
	Body  string
}

var copies = map[string]map[string]localizedCopy{
	"appointment_requested": {
		"ar": {Title: "طلب موعد جديد", Body: "طلب مريض موعداً جديداً."},
		"fr": {Title: "Nouvelle demande de RDV", Body: "Un patient a demandé un rendez-vous."},
	},
	"appointment_approved": {
		"ar": {Title: "تم تأكيد الموعد", Body: "تمت الموافقة على موعدك."},
		"fr": {Title: "RDV confirmé", Body: "Votre rendez-vous a été confirmé."},
	},
	"appointment_rejected": {
		"ar": {Title: "تم رفض الموعد", Body: "تم رفض موعدك."},
		"fr": {Title: "RDV refusé", Body: "Votre rendez-vous a été refusé."},
	},
	"appointment_rescheduled": {
		"ar": {Title: "تم إعادة جدولة الموعد", Body: "اقترح الطبيب موعداً جديداً."},
		"fr": {Title: "RDV reprogrammé", Body: "Votre médecin a proposé un nouveau créneau."},
	},
	"appointment_cancelled": {
		"ar": {Title: "تم إلغاء الموعد", Body: "تم إلغاء موعدك."},
		"fr": {Title: "RDV annulé", Body: "Votre rendez-vous a été annulé."},
	},
	"appointment_ready": {
		"ar": {Title: "الطبيب جاهز", Body: "الطبيب جاهز لاستقبالك."},
		"fr": {Title: "Le médecin est prêt", Body: "Le médecin est prêt à vous recevoir."},
	},
	"reschedule_requested": {
		"ar": {Title: "طلب تأجيل", Body: "طلب مريض تأجيل موعده."},
		"fr": {Title: "Demande de report", Body: "Un patient a demandé à reporter son rendez-vous."},
	},
	"vacation_appointment_cancelled": {
		"ar": {Title: "تم إلغاء الموعد", Body: "أُلغي موعدك بسبب إجازة الطبيب."},
		"fr": {Title: "RDV annulé", Body: "Votre rendez-vous a été annulé en raison des congés du médecin."},
	},
	"doctor_back_from_vacation": {
		"ar": {Title: "الطبيب متاح", Body: "{{doctor_name}} عاد ويقبل المواعيد."},
		"fr": {Title: "Médecin disponible", Body: "{{doctor_name}} est de retour et accepte les rendez-vous."},
	},
	"follow_up_created": {
		"ar": {Title: "متابعة جديدة", Body: "أنشأ طبيبك متابعة لك."},
		"fr": {Title: "Nouveau suivi", Body: "Votre médecin a créé un suivi pour vous."},
	},
	"follow_up_reserved": {
		"ar": {Title: "موعد متابعة", Body: "حجز الطبيب موعداً لمتابعتك."},
		"fr": {Title: "RDV de suivi", Body: "Votre médecin a réservé un rendez-vous pour votre suivi."},
	},
	"appointment_reminder_48": {
		"ar": {Title: "تذكير بالموعد", Body: "موعدك بعد 48 ساعة."},
		"fr": {Title: "Rappel de rendez-vous", Body: "Votre rendez-vous est dans 48 heures."},
	},
	"appointment_reminder_24": {
		"ar": {Title: "تذكير بالموعد", Body: "موعدك غداً."},
		"fr": {Title: "Rappel de rendez-vous", Body: "Votre rendez-vous est dans 24 heures."},
	},
	"verification_documents_required": {
		"ar": {Title: "مطلوب رفع الملفات", Body: "يرجى رفع وثائق التحقق (الترخيص والدبلوم) لإكمال اعتماد حسابك."},
		"fr": {Title: "Documents requis", Body: "Veuillez téléverser vos pièces de vérification (licence, diplôme) pour finaliser votre approbation."},
	},
	"doctor_pending_verification": {
		"ar": {Title: "طبيب جديد", Body: "{{doctor_name}} سجّل وينتظر التحقق."},
		"fr": {Title: "Nouveau médecin", Body: "{{doctor_name}} s'est inscrit et attend une vérification."},
	},
}

func normalizeLang(lang string) string {
	if lang == "fr" {
		return "fr"
	}
	return "ar"
}

func Translate(eventType, lang string, params map[string]string) (title, body string) {
	lang = normalizeLang(lang)
	byLang, ok := copies[eventType]
	if !ok {
		return eventType, ""
	}
	copy, ok := byLang[lang]
	if !ok {
		copy = byLang["ar"]
	}
	title = copy.Title
	body = copy.Body
	for k, v := range params {
		body = strings.ReplaceAll(body, "{{"+k+"}}", v)
		title = strings.ReplaceAll(title, "{{"+k+"}}", v)
	}
	return title, body
}
