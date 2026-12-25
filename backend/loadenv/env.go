package loadenv

import (
	"log"
	"net/netip"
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
	return loadClinicSet("OPD_NCD_CLINICS", "001,002,027,028,047,048,057")
}

// LoadGeneralClinics อ่าน OPD_GENERAL_CLINICS รหัส clinic ที่นับเป็น OPD ทั่วไป (default: 031 โรคทั่วไป)
func LoadGeneralClinics() map[string]bool {
	return loadClinicSet("OPD_GENERAL_CLINICS", "031")
}

func loadClinicSet(key, def string) map[string]bool {
	s := strings.TrimSpace(os.Getenv(key))
	if s == "" {
		s = def
	}
	set := map[string]bool{}
	for _, c := range strings.Split(s, ",") {
		if c = strings.TrimSpace(c); c != "" {
			set[c] = true
		}
	}
	return set
}

// LoadAllowIPs อ่าน OPD_ALLOW_IPS เครื่องที่เรียก API ได้ (IP หรือ CIDR คั่นด้วย ,) ว่าง = ไม่จำกัด
func LoadAllowIPs() []netip.Prefix {
	var list []netip.Prefix
	for _, s := range strings.Split(os.Getenv("OPD_ALLOW_IPS"), ",") {
		if s = strings.TrimSpace(s); s == "" {
			continue
		}
		if p, err := netip.ParsePrefix(s); err == nil {
			list = append(list, p)
		} else if a, err := netip.ParseAddr(s); err == nil {
			list = append(list, netip.PrefixFrom(a, a.BitLen()))
		} else {
			log.Fatalf("[ENV] OPD_ALLOW_IPS='%s' ไม่ใช่ IP หรือ CIDR", s)
		}
	}
	return list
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
