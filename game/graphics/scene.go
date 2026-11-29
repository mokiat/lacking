package graphics

import (
	"time"

	"github.com/mokiat/gblob"
	"github.com/mokiat/gog/ds"
	"github.com/mokiat/gog/opt"
	"github.com/mokiat/gomath/dprec"
	"github.com/mokiat/lacking/core/spatial/query3d"
	"github.com/mokiat/lacking/render"
)

const (
	// staticMeshInitialCapacity is the number of static meshes that a scene
	// can hold before it has to grow its spatial index.
	staticMeshInitialCapacity = 4096
)

func newScene(engine *Engine, renderer *sceneRenderer) *Scene {
	return &Scene{
		engine:   engine,
		renderer: renderer,

		skies: ds.PreallocatedList[*Sky](1),

		staticMeshTree: query3d.NewBVHTree[uint32](query3d.BVHTreeSettings{
			// Static meshes never move, so there is no need for a margin.
			AABBMargin:          opt.V(0.0),
			InitialNodeCapacity: opt.V(uint32(staticMeshInitialCapacity * 2)),
			InitialItemCapacity: opt.V(uint32(staticMeshInitialCapacity)),
		}),

		dynamicMeshPool: ds.EmptyPool[Mesh](),
		dynamicMeshSet: query3d.NewBag[*Mesh](query3d.BagSettings{
			InitialItemCapacity: opt.V(uint32(1024)),
		}),

		ambientLightPool: ds.EmptyPool[AmbientLight](),
		ambientLightSet: query3d.NewBag[*AmbientLight](query3d.BagSettings{
			InitialItemCapacity: opt.V(uint32(4)),
		}),

		pointLightPool: ds.EmptyPool[PointLight](),
		pointLightSet: query3d.NewBag[*PointLight](query3d.BagSettings{
			InitialItemCapacity: opt.V(uint32(128)),
		}),

		spotLightPool: ds.EmptyPool[SpotLight](),
		spotLightSet: query3d.NewBag[*SpotLight](query3d.BagSettings{
			InitialItemCapacity: opt.V(uint32(128)),
		}),

		directionalLightPool: ds.EmptyPool[DirectionalLight](),
		directionalLightSet: query3d.NewBag[*DirectionalLight](query3d.BagSettings{
			InitialItemCapacity: opt.V(uint32(16)),
		}),
	}
}

// Scene represents a collection of 3D render entities
// that comprise a single visual scene.
type Scene struct {
	engine   *Engine
	renderer *sceneRenderer

	gameTime time.Duration

	skies *ds.List[*Sky]

	staticMeshes   []StaticMesh
	staticMeshTree *query3d.BVHTree[uint32]

	dynamicMeshPool *ds.Pool[Mesh]
	dynamicMeshSet  *query3d.Bag[*Mesh]

	ambientLightPool *ds.Pool[AmbientLight]
	ambientLightSet  *query3d.Bag[*AmbientLight]

	pointLightPool *ds.Pool[PointLight]
	pointLightSet  *query3d.Bag[*PointLight]

	spotLightPool *ds.Pool[SpotLight]
	spotLightSet  *query3d.Bag[*SpotLight]

	directionalLightPool *ds.Pool[DirectionalLight]
	directionalLightSet  *query3d.Bag[*DirectionalLight]

	activeCamera *Camera
}

// Engine returns the graphics engine that owns this scene.
func (s *Scene) Engine() *Engine {
	return s.engine
}

// ActiveCamera returns the currently active camera for this scene.
func (s *Scene) ActiveCamera() *Camera {
	return s.activeCamera
}

// SetActiveCamera changes the active camera for this scene.
func (s *Scene) SetActiveCamera(camera *Camera) {
	s.activeCamera = camera
}

// CreateCamera creates a new camera object to be
// used with this scene.
func (s *Scene) CreateCamera() *Camera {
	result := newCamera(s)
	if s.activeCamera == nil {
		s.activeCamera = result
	}
	return result
}

// CreateAmbientLight creates a new AmbientLight object to be used
// within this scene.
func (s *Scene) CreateAmbientLight(info AmbientLightInfo) *AmbientLight {
	return newAmbientLight(s, info)
}

// CreatePointLight creates a new PointLight object to be used
// within this scene.
func (s *Scene) CreatePointLight(info PointLightInfo) *PointLight {
	return newPointLight(s, info)
}

// CreateSpotLight creates a new SpotLight object to be used
// within this scene.
func (s *Scene) CreateSpotLight(info SpotLightInfo) *SpotLight {
	return newSpotLight(s, info)
}

// CreateDirectionalLight creates a new DirectionalLight object to be
// used within this scene.
func (s *Scene) CreateDirectionalLight(info DirectionalLightInfo) *DirectionalLight {
	return newDirectionalLight(s, info)
}

// CreateSky creates a new Sky object to be used within this scene.
func (s *Scene) CreateSky(info SkyInfo) *Sky {
	return newSky(s, info)
}

// CreateStaticMesh creates a new static mesh to be rendered in this scene.
//
// Static meshes cannot be removed from a scene but are rendered more
// efficiently.
func (s *Scene) CreateStaticMesh(info StaticMeshInfo) {
	createStaticMesh(s, info)
}

// CreateMesh creates a new mesh instance from the specified
// template and places it in the scene.
func (s *Scene) CreateMesh(info MeshInfo) *Mesh {
	return newMesh(s, info)
}

// CreateArmature creates an armature to be used with meshes.
func (s *Scene) CreateArmature(info ArmatureInfo) *Armature {
	definition := info.Definition
	boneCount := len(definition.inverseBindMatrices)
	return &Armature{
		id:                s.engine.pickFreeArmatureID(),
		inverseMatrices:   definition.inverseBindMatrices,
		uniformBufferData: make(gblob.LittleEndianBlock, boneCount*64),
	}
}

func (s *Scene) Ray(viewport Viewport, camera *Camera, x, y int) (dprec.Vec3, dprec.Vec3) {
	return s.renderer.Ray(viewport, camera, x, y)
}

func (s *Scene) Point(viewport Viewport, camera *Camera, position dprec.Vec3) opt.T[dprec.Vec2] {
	return s.renderer.Point(viewport, camera, position)
}

func (s *Scene) Update(elapsedTime time.Duration) {
	s.gameTime += elapsedTime
}

// Render draws this scene to the specified viewport
// looking through the specified camera.
func (s *Scene) Render(framebuffer render.Framebuffer, viewport Viewport) {
	if s.activeCamera != nil {
		s.renderer.Render(framebuffer, viewport, s, s.activeCamera)
	}
}

// Delete removes this scene and releases all
// entities allocated for it.
func (s *Scene) Delete() {
	s.ambientLightPool = nil
	s.pointLightPool = nil
	s.spotLightPool = nil
	s.directionalLightPool = nil
}
