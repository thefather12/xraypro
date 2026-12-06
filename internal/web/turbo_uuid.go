package web

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"

	"x-ui/internal/logger"
	"x-ui/internal/web/service"
)

// Servidor de validación de vencimiento por UUID para la app TURBO-VPN.
//
// La app consulta GET http://<host>:89/?uuid=<uuid> y espera un JSON
// {"days": N}: N > 0 = activo con N días restantes; 0 = vencido,
// deshabilitado o no encontrado (la app desconecta). El vencimiento se
// administra desde el panel con la fecha de expiración de cada cliente.
//
// El puerto se configura con el ajuste "turboUuidPort" (89 por defecto;
// 0 lo desactiva). El mismo chequeo queda expuesto en el puerto del panel
// como <basePath>turbo/uuid?uuid=... para probarlo sin abrir el 89.

var turboInboundService service.InboundService

func turboUuidHandler(w http.ResponseWriter, r *http.Request) {
	uuid := r.URL.Query().Get("uuid")
	status := turboInboundService.GetTurboUuidStatus(uuid)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(status)
}

// startTurboUuidServer levanta el listener dedicado en el puerto
// configurado. Un fallo al abrir el puerto solo se registra: el panel
// sigue funcionando sin el chequeo.
func (s *Server) startTurboUuidServer() {
	port, err := s.settingService.GetTurboUuidPort()
	if err != nil || port <= 0 {
		logger.Info("Turbo UUID check server disabled (turboUuidPort=0)")
		return
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", turboUuidHandler)
	listen, _ := s.settingService.GetListen()
	addr := net.JoinHostPort(listen, fmt.Sprintf("%d", port))
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Error("Turbo UUID check server could not listen on ", addr, ": ", err)
		return
	}
	s.turboUuidServer = &http.Server{Handler: mux}
	logger.Info("Turbo UUID check server running HTTP on ", listener.Addr())
	go func() {
		_ = s.turboUuidServer.Serve(listener)
	}()
}
