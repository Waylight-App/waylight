package demo

import (
	"net/http"
	"time"
)

// Download clients of the showcase.
const (
	QBittorrentURL = "http://qbittorrent.demo.invalid:8080"
	SABnzbdURL     = "http://sabnzbd.demo.invalid:8085"
)

func init() {
	handle(hostIs("qbittorrent.demo.invalid"), qBittorrent)
	handle(hostIs("sabnzbd.demo.invalid"), sabNZBd)
}

func qBittorrent(req *http.Request, _ time.Time) (int, string, string) {
	switch req.URL.Path {
	case "/api/v2/auth/login", "/api/v2/auth/logout":
		return http.StatusOK, "text/plain", "Ok."
	case "/api/v2/torrents/info":
		return jsonOK(`[{"name":"debian-13.2.0-amd64-DVD-1.iso","state":"downloading","progress":0.64,"size":4000000000,"dlspeed":8600000,"eta":170},
			{"name":"ubuntu-26.04-desktop-amd64.iso","state":"stalledDL","progress":0.18,"size":6100000000,"dlspeed":0,"eta":8640000},
			{"name":"Big.Buck.Bunny.2160p","state":"stoppedDL","progress":0.41,"size":2300000000,"dlspeed":0,"eta":8640000}]`)
	}
	return http.StatusNotFound, "text/plain", "not found"
}

func sabNZBd(req *http.Request, _ time.Time) (int, string, string) {
	if req.URL.Path != "/api" {
		return http.StatusNotFound, "text/plain", "not found"
	}
	return jsonOK(`{"queue":{"paused":false,"kbpersec":"5120.00","slots":[
		{"filename":"Sintel.2010.1080p","status":"Downloading","percentage":"37","mb":"1740","timeleft":"0:03:34"},
		{"filename":"Tears.of.Steel.1080p","status":"Queued","percentage":"0","mb":"1280","timeleft":"0:07:50"}]}}`)
}
