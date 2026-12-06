package service

import (
	"strings"
	"time"
)

// TurboUuidStatus es la respuesta de validación de vencimiento que consume
// la app TURBO-VPN (GET /?uuid=... en el puerto 89): {"days": N}.
// days > 0 = UUID activo con N días restantes; days = 0 = vencido,
// deshabilitado o no encontrado (la app desconecta).
type TurboUuidStatus struct {
	Found      bool   `json:"found"`
	Days       int    `json:"days"`
	ExpiryTime int64  `json:"expiryTime"`
	Email      string `json:"email,omitempty"`
	Enable     bool   `json:"enable"`
}

// turboUnlimitedDays es lo que se reporta cuando el cliente no tiene fecha
// de vencimiento (ExpiryTime = 0): la app exige un número positivo.
const turboUnlimitedDays = 3650

const turboDayMillis = int64(24 * time.Hour / time.Millisecond)

// GetTurboUuidStatus busca un cliente por su UUID en todos los inbounds y
// calcula los días restantes según su ExpiryTime del panel.
func (s *InboundService) GetTurboUuidStatus(uuid string) TurboUuidStatus {
	status := TurboUuidStatus{Found: false, Days: 0}
	uuid = strings.TrimSpace(uuid)
	if uuid == "" {
		return status
	}
	inbounds, err := s.GetAllInbounds()
	if err != nil {
		return status
	}
	now := time.Now().UnixMilli()
	for _, inbound := range inbounds {
		clients, err := s.GetClients(inbound)
		if err != nil {
			continue
		}
		for _, client := range clients {
			if !strings.EqualFold(client.ID, uuid) {
				continue
			}
			status.Found = true
			status.Email = client.Email
			status.Enable = client.Enable
			status.ExpiryTime = client.ExpiryTime
			if !client.Enable {
				status.Days = 0
				return status
			}
			switch {
			case client.ExpiryTime == 0:
				// Sin vencimiento.
				status.Days = turboUnlimitedDays
			case client.ExpiryTime < 0:
				// Vencimiento diferido: el plazo (en ms) empieza con el
				// primer uso; mientras siga negativo, quedan esos días.
				status.Days = int((-client.ExpiryTime + turboDayMillis - 1) / turboDayMillis)
			case client.ExpiryTime <= now:
				status.Days = 0
			default:
				remaining := client.ExpiryTime - now
				status.Days = int((remaining + turboDayMillis - 1) / turboDayMillis)
			}
			return status
		}
	}
	return status
}
