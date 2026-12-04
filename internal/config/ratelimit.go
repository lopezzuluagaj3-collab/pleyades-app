package config

import "strconv"

// RateLimit devuelve la tasa por segundo y la rafaga del rate limiter por IP.
// Los valores por defecto (20 y 50) son los de produccion; se pueden subir
// con RATE_LIMIT_RPS y RATE_LIMIT_BURST para pruebas de carga.
func RateLimit() (ratePerSecond, burst float64) {
	return getFloatEnv("RATE_LIMIT_RPS", 20.0), getFloatEnv("RATE_LIMIT_BURST", 50.0)
}

func getFloatEnv(key string, defaultValue float64) float64 {
	v, err := strconv.ParseFloat(getEnv(key, ""), 64)
	if err != nil || v <= 0 {
		return defaultValue
	}
	return v
}
