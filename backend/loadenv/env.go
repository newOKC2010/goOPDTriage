package loadenv

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

func init() {
	// load .env ถ้ามี (dev) ถ้าไม่มีให้อ่านจาก environment (docker)
	_ = godotenv.Load()
}

func LoadPort() string {
	return os.Getenv("PORT")
}

// LoadDBURL - คืน DB URL ตาม SELECT_START_DB (DEV/PROD)
func LoadDBURL() string {
	switch os.Getenv("SELECT_START_DB") {
	case "PROD":
		return os.Getenv("DB_URL_PROD")
	default:
		return os.Getenv("DB_URL_DEV")
	}
}

// LoadWaitThreshold อ่าน OPD_WAIT_THRESHOLD รูปแบบ "40s" "40m" "1h" "1d" (default 40m)
func LoadWaitThreshold() time.Duration {
	s := strings.TrimSpace(os.Getenv("OPD_WAIT_THRESHOLD"))
	if d, err := time.ParseDuration(s); err == nil && d > 0 {
		return d // s/m/h ใช้ stdlib ได้เลย
	}
	if strings.HasSuffix(s, "d") {
		if n, err := strconv.Atoi(strings.TrimSuffix(s, "d")); err == nil && n > 0 {
			return time.Duration(n) * 24 * time.Hour
		}
	}
	if s != "" {
		log.Printf("[ENV] OPD_WAIT_THRESHOLD='%s' ใช้ไม่ได้ ใช้ default 40m", s)
	}
	return 40 * time.Minute
}

// LoadNCDClinics อ่าน OPD_NCD_CLINICS รหัส clinic ที่นับเป็น NCD (คั่นด้วย ,)
// default: เบาหวาน 001, ความดัน 002, ไต 027/047/048/057, warfarin 028
func LoadNCDClinics() map[string]bool {
	s := strings.TrimSpace(os.Getenv("OPD_NCD_CLINICS"))
	if s == "" {
		s = "001,002,027,028,047,048,057"
	}
	set := map[string]bool{}
	for _, c := range strings.Split(s, ",") {
		if c = strings.TrimSpace(c); c != "" {
			set[c] = true
		}
	}
	return set
}

func LoadCORS() CORS {
	credentials, _ := strconv.ParseBool(os.Getenv("CORS_CREDENTIALS"))
	return CORS{
		Origins:     strings.Split(os.Getenv("CORS_ORIGINS"), ","),
		Credentials: credentials,
		Methods:     strings.Split(os.Getenv("CORS_METHODS"), ","),
		Headers:     strings.Split(os.Getenv("CORS_HEADERS"), ","),
	}
}
