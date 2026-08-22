package transport
import (
 "bytes"
 "example.com/skyroute/internal/catalog"
 "example.com/skyroute/internal/domain"
 "example.com/skyroute/internal/planner"
 "example.com/skyroute/internal/service"
 "example.com/skyroute/internal/storage"
 "net/http"
 "net/http/httptest"
 "testing"
)
func TestUnknownObservationSiteStatus(t *testing.T) { s:=storage.NewMemory(); h:=New(service.New(catalog.New(s),planner.New(s),s)); r:=httptest.NewRequest(http.MethodPost,"/api/observations",bytes.NewBufferString(`{"site_id":"missing","target":"M42","signal":1,"captured_at":"2026-08-22T20:00:00Z"}`)); w:=httptest.NewRecorder(); h.ServeHTTP(w,r); if w.Code!=http.StatusNotFound { t.Fatalf("status=%d body=%s",w.Code,w.Body.String()) } }
func TestKnownObservationStillCreated(t *testing.T) { s:=storage.NewMemory(); h:=New(service.New(catalog.New(s),planner.New(s),s)); site:=domain.Site{ID:"ridge",Name:"Ridge",Latitude:1,Longitude:2,Instruments:[]string{"scope-a"}}; b:=bytes.NewBufferString(`{"id":"obs","site_id":"ridge","target":"M42","signal":1,"captured_at":"2026-08-22T20:00:00Z"}`); r:=httptest.NewRequest(http.MethodPost,"/api/sites",bytes.NewBufferString(`{"id":"ridge","name":"Ridge","latitude":1,"longitude":2,"instruments":["scope-a"]}`)); w:=httptest.NewRecorder(); h.ServeHTTP(w,r); if w.Code!=201 {t.Fatal(w.Code)}; _=site; r=httptest.NewRequest(http.MethodPost,"/api/observations",b); w=httptest.NewRecorder(); h.ServeHTTP(w,r); if w.Code!=201 { t.Fatalf("status=%d",w.Code) } }
