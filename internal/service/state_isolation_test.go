package service

import (
 "context"
 "testing"
 "time"
 "example.com/skyroute/internal/catalog"
 "example.com/skyroute/internal/domain"
 "example.com/skyroute/internal/planner"
 "example.com/skyroute/internal/storage"
)
func newStateApp() *App { s:=storage.NewMemory(); return New(catalog.New(s), planner.New(s), s) }
func TestStateIsolationAcrossSiteBoundary(t *testing.T) {
 a:=newStateApp(); in:=domain.Site{ID:"ridge",Name:"Ridge",Latitude:1,Longitude:2,Instruments:[]string{"scope-a"}}
 out,err:=a.RegisterSite(context.Background(),in); if err!=nil { t.Fatal(err) }
 out.Instruments[0]="tampered"
 got,err:=a.GetSite(context.Background(),"ridge"); if err!=nil { t.Fatal(err) }
 if got.Instruments[0]!="scope-a" { t.Fatalf("stored site changed through returned value: %#v",got) }
}
func TestStateIsolationAcrossObservationBoundary(t *testing.T) {
 a:=newStateApp(); _,_ = a.RegisterSite(context.Background(),domain.Site{ID:"ridge",Name:"Ridge",Latitude:1,Longitude:2,Instruments:[]string{"scope-a"}})
 out,err:=a.Capture(context.Background(),domain.Observation{ID:"obs-1",SiteID:"ridge",Target:"M42",Signal:4,CapturedAt:time.Unix(10,0),Tags:[]string{"nebula"}}); if err!=nil { t.Fatal(err) }
 out.Tags[0]="tampered"
 got:=a.Observations(context.Background(),domain.ObservationFilter{Target:"M42"})
 if len(got)!=1 || got[0].Tags[0]!="nebula" { t.Fatalf("stored observation changed through returned value: %#v",got) }
}
func TestNormalizationDoesNotMutateCaller(t *testing.T) {
 a:=newStateApp(); raw:=[]string{" Scope-A ","scope-a"}; _,err:=a.RegisterSite(context.Background(),domain.Site{ID:"ridge",Name:"Ridge",Latitude:1,Longitude:2,Instruments:raw}); if err!=nil { t.Fatal(err) }
 if raw[0]!=" Scope-A " || raw[1]!="scope-a" { t.Fatalf("input instruments mutated: %#v",raw) }
}
