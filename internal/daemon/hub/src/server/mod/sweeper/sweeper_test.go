package sweeper

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yorun.ai/vine/internal/core/skel"
	"go.yorun.ai/vine/internal/daemon/hub/api/watched"
	"go.yorun.ai/vine/internal/daemon/hub/src/server/comp/watchserver"
	"go.yorun.ai/vine/internal/daemon/hub/src/server/core"
	"go.yorun.ai/vine/internal/daemon/hub/src/server/mod/syncer"
)

type _SweeperRegistryRepo struct {
	core.RegistryRepo

	leases     []core.AppHeartbeat
	status     *core.AppStatus
	statusOK   bool
	removedApp []string
}

func (r *_SweeperRegistryRepo) ListExpiredAppLeases() []core.AppHeartbeat {
	leases := r.leases
	r.leases = nil
	return leases
}

func (r *_SweeperRegistryRepo) GetAppStatus(string, string) (*core.AppStatus, bool) {
	return r.status, r.statusOK
}

func (r *_SweeperRegistryRepo) RemoveAppStatus(appName string, instanceId string) {
	r.removedApp = append(r.removedApp, appName+":"+instanceId)
}

type _SweeperSchemaRepo struct {
	core.SchemaRepo
	released []string
	views    []core.DomainSchemaView
	failList bool
}

func (r *_SweeperSchemaRepo) ReleaseDomainSchemas(ownerName string, ownerId string) {
	r.released = append(r.released, ownerName+":"+ownerId)
}

func (*_SweeperSchemaRepo) SaveDomainSchemasJSON(string, string, []skel.JSON) {}

func (r *_SweeperSchemaRepo) ListDomainSchemaViews() []core.DomainSchemaView {
	if r.failList {
		panic("schema snapshot unavailable")
	}
	return r.views
}

type _SweeperPortalSiteRepo struct {
	core.PortalSiteRepo
	entries   []*core.PortalSite
	failList  bool
	listCalls int
}

func (r *_SweeperPortalSiteRepo) List() []*core.PortalSite {
	r.listCalls++
	if r.failList {
		panic("portal sites unavailable")
	}
	return r.entries
}

func TestSweeperSkipsLiveLeaseStatus(t *testing.T) {
	registryRepo := &_SweeperRegistryRepo{
		leases: []core.AppHeartbeat{{Name: "demo.app", InstanceId: "instance-1"}},
		status: &core.AppStatus{
			Name:       "demo.app",
			InstanceId: "instance-1",
			ExpiresAt:  time.Now().Add(time.Minute),
		},
		statusOK: true,
	}
	schemaRepo := &_SweeperSchemaRepo{}
	target := &Sweeper{
		PortalInstanceCore: &core.PortalInstanceCore{PortalInstanceRepo: &_SweeperPortalInstanceRepo{}},
		RegistryCore: &core.RegistryCore{
			RegistryRepo: registryRepo,
			SchemaRepo:   schemaRepo,
		},
	}

	target.sweepExpiredLeases()

	assert.Empty(t, registryRepo.removedApp)
	assert.Empty(t, schemaRepo.released)
}

func TestSweeperUnregistersExpiredLeaseStatus(t *testing.T) {
	watchServer := watchserver.NewServerForTest()
	defer watchServer.AfterAppStop()
	syncerModule := &syncer.Syncer{WatchServer: watchServer}
	syncerModule.DIInit()
	registryRepo := &_SweeperRegistryRepo{
		leases: []core.AppHeartbeat{{Name: "demo.app", InstanceId: "instance-1"}},
		status: &core.AppStatus{
			Name:       "demo.app",
			InstanceId: "instance-1",
			ExpiresAt:  time.Now().Add(-time.Minute),
		},
		statusOK: true,
	}
	schemaRepo := &_SweeperSchemaRepo{views: []core.DomainSchemaView{{
		DomainVersion: core.DomainSchemaVersion{
			Schema: &skel.DomainSchema{
				Services: []*skel.ServiceSchema{{
					SkelName: "demo.Service",
					Hash:     "service-main",
					Audiences: []*skel.ActorAudienceSchema{{
						SkelName: "demo.Actor",
					}},
				}},
			},
			Main: true,
		},
		Services: []core.SchemaVersion[*skel.ServiceSchema]{{
			Schema: &skel.ServiceSchema{
				SkelName: "demo.Service",
				Hash:     "service-main",
			},
			SkelName:   "demo.Service",
			SchemaHash: "service-main",
			Main:       true,
		}},
	}}}
	portalSiteRepo := &_SweeperPortalSiteRepo{entries: []*core.PortalSite{{
		Id:            1,
		Name:          "demo-rpc",
		Type:          core.PortalSiteTypeRPCGW,
		ActorSkelName: "demo.Actor",
		RpcgwServices: []string{"demo.Service"},
		Enabled:       true,
	}}}
	target := &Sweeper{
		PortalInstanceCore: &core.PortalInstanceCore{PortalInstanceRepo: &_SweeperPortalInstanceRepo{}},
		SchemaRepo:         schemaRepo,
		PortalSiteCore:     &core.PortalSiteCore{PortalSiteRepo: portalSiteRepo, SchemaRepo: schemaRepo},
		Syncer:             syncerModule,
		RegistryCore: &core.RegistryCore{
			RegistryRepo: registryRepo,
			SchemaRepo:   schemaRepo,
		},
	}

	target.sweepExpiredLeases()

	assert.Equal(t, []string{"demo.app:instance-1"}, registryRepo.removedApp)
	assert.Equal(t, []string{"demo.app:instance-1"}, schemaRepo.released)
	value, ok := watchServer.Get(watched.FormatPortalSiteKey("demo-rpc"))
	assert.True(t, ok)
	assert.JSONEq(t, `{
		"name": "demo-rpc",
		"type": "RPCGW",
		"actorVia": {
			"actorSkelName": "demo.Actor",
			"actorVia": ""
		},
		"cors": {
			"mode": "",
			"allowedOrigins": []
		},
		"rpcgwConfig": {
			"services": [
				{"skelName": "demo.Service"}
			]
		}
	}`, value)
}

type _SweeperPortalInstanceRepo struct {
	core.PortalInstanceRepo

	leases  []string
	removed []string
}

func (r *_SweeperPortalInstanceRepo) ListExpiredLeases() []string {
	leases := r.leases
	r.leases = nil
	return leases
}

func (r *_SweeperPortalInstanceRepo) Remove(instanceId string) {
	r.removed = append(r.removed, instanceId)
}

func TestSweeperRemovesExpiredPortalInstances(t *testing.T) {
	portalRepo := &_SweeperPortalInstanceRepo{leases: []string{"instance-1", "instance-2"}}
	target := &Sweeper{
		PortalInstanceCore: &core.PortalInstanceCore{PortalInstanceRepo: portalRepo},
		RegistryCore: &core.RegistryCore{
			RegistryRepo: &_SweeperRegistryRepo{},
			SchemaRepo:   &_SweeperSchemaRepo{},
		},
	}

	target.sweepExpiredLeases()

	assert.Equal(t, []string{"instance-1", "instance-2"}, portalRepo.removed)
}

func (r *_SweeperPortalInstanceRepo) GetById(instanceId string) (*core.PortalInstance, bool) {
	return &core.PortalInstance{InstanceId: instanceId, ExpiresAt: time.Now().Add(-time.Minute)}, true
}

func TestSweeperRetriesPublicationAfterCleanup(t *testing.T) {
	for _, stage := range []string{"schemas", "portal sites"} {
		t.Run(stage, func(t *testing.T) {
			server := watchserver.NewServerForTest()
			t.Cleanup(server.AfterAppStop)
			publisher := &syncer.Syncer{WatchServer: server}
			publisher.DIInit()
			registryRepo := &_SweeperRegistryRepo{
				leases:   []core.AppHeartbeat{{Name: "demo.app", InstanceId: "old"}},
				status:   &core.AppStatus{Name: "demo.app", InstanceId: "old", ExpiresAt: time.Now().Add(-time.Minute)},
				statusOK: true,
			}
			schemas := &_SweeperSchemaRepo{failList: stage == "schemas"}
			sites := &_SweeperPortalSiteRepo{failList: stage == "portal sites"}
			target := &Sweeper{
				PortalInstanceCore: &core.PortalInstanceCore{PortalInstanceRepo: &_SweeperPortalInstanceRepo{}},
				RegistryCore:       &core.RegistryCore{RegistryRepo: registryRepo, SchemaRepo: schemas},
				SchemaRepo:         schemas,
				PortalSiteCore:     &core.PortalSiteCore{PortalSiteRepo: sites, SchemaRepo: schemas},
				Syncer:             publisher,
			}
			require.Panics(t, target.sweepExpiredLeases)
			require.Equal(t, []string{"demo.app:old"}, registryRepo.removedApp)
			require.True(t, target.syncPending)
			schemas.failList = false
			sites.failList = false
			target.sweepExpiredLeases()
			require.False(t, target.syncPending)
			calls := sites.listCalls
			target.sweepExpiredLeases()
			require.Equal(t, calls, sites.listCalls, "successful publication does not need another retry")
		})
	}
}
