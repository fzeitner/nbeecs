// InitPatchesList initializes flower patches based on configuration information.
//
// This system creates the flower patch entities that serve as resource sources for
// foraging bees. Patches provide nectar and pollen stores that can be collected
// by foraging squadrons during the simulation.
//
// Loading Process:
//  1. Get initial patch parameters from configuration
//  2. Create patch factory for entity creation
//  3. Copy direct configuration patches to a combined array
//  4. If file path provided, load patches from external file
//  5. Append file-loaded patches to the configuration patches
//  6. Use factory to create entities for all patches

// Data Sources:
//   - Direct configuration: Patches specified in [params.InitialPatches].Patches
//   - External files: Patches loaded from JSON/text files in working directory
//   - Combined: Both sources can be used together, with files adding to direct config
//
// Patch Configuration:
//   - Each patch has properties like location, resource capacity, and characteristics
//   - Patches are created as entities using the [globals.PatchFactory]
//   - Multiple patches can be defined to create various foraging scenarios
package sys

import (
	"fmt"
	"log"
	"path"

	"github.com/fzeitner/nbeecs/comp"
	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"
	"github.com/fzeitner/nbeecs/util"

	"github.com/mlange-42/ark/ecs"
)

// InitPatchesList initializes flower patches based on the information
// in [params.InitialPatches].
type InitPatchesList struct{}

func (s *InitPatchesList) Initialize(w *ecs.World) {
	patches := ecs.GetResource[params.InitialPatches](w)
	fac := globals.NewPatchFactory(w)

	allPatches := append([]comp.PatchConfig{}, patches.Patches...)
	if patches.File != "" {
		wd := ecs.GetResource[params.WorkingDirectory](w).Path
		path := path.Join(wd, patches.File)
		pch, err := util.PatchesFromFile(path)
		if err != nil {
			log.Fatal(fmt.Errorf("error reading patches file '%s': %s", patches.File, err.Error()))
		}
		allPatches = append(allPatches, pch...)
	}

	fac.CreatePatches(allPatches)
}

func (s *InitPatchesList) Update(w *ecs.World) {}

func (s *InitPatchesList) Finalize(w *ecs.World) {}
