// InitNbeecs initializes enhanced nursing and consumption systems for the Nbeecs simulation.
//
// This system sets up the brood care and resource consumption models
// that distinguish the nbeecs implementation from the original BEEHAVE model.
// These enhancements provide more realistic representation of colony physiology
// and nutritional ecology.
//
// Enhanced Features:
//   - Age-specific larval consumption patterns
//   - Nurse bee labor allocation metrics
//   - Protein factor dynamics for brood care
//   - Winter bee characteristics for diapause
//   - Extended nursing statistics tracking
//
// Consumption Modeling:
//   - Worker larvae: 6-day consumption curve based on exponential growth
//   - Drone larvae: 7-day consumption curve based on size relative to workers
//   - Separate honey and pollen intake distributions
//   - Daily intake percentages spread across larval development
//
// Scientific Basis:
//   - Worker growth: Bishop (1961) exponential growth patterns
//   - Worker jelly: Brouwers & Beetsma (1987) sugar/protein content measurement
//   - Drone growth: relative to worker growth from Matsuka et al. (1973)
//   - Total intake budgets: aligned with original BEEHAVE parametrization
//
// Distribution Curves:
//   - Low intake in early days (<1% of total)
//   - Peak consumption around middle of development
//   - Reduced intake near pupation
//   - Drones peak later than workers due to longer development
//   - pollen intake peaks earlier than honey intake
//
// Initialization Components:
//   - Daily consumption arrays for worker drone larvae (honey and pollen)
//   - Nursing statistics and globals resource structures
//   - Winter bee characteristics on forager entities
package sys

import (
	"github.com/fzeitner/nbeecs/comp"
	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"
	"math/rand/v2"

	"github.com/mlange-42/ark/ecs"
)

// InitNbeecs initializes and adds the resources
// necessary to run nbeecs.
type InitNbeecs struct {
	nGlobals       *globals.NursingGlobals
	nurseCons      *params.ConsumptionRework
	nurseParams    *params.NursingRework
	oldNurseParams *params.Nursing

	foragerFilter *ecs.Filter1[comp.Activity]
	source        rand.Source
}

func (s *InitNbeecs) Initialize(w *ecs.World) {
	// nbeecs consumption changes to larvae get initializd here
	s.nurseCons = ecs.GetResource[params.ConsumptionRework](w)
	// assume (partly reduced) budgets based on the parametrization of original BEEHAVE, but spread throughout the different stages
	// of development. Brouwers & Beetsma 1987 show the sugar and protein content of jelly provided to different larvae over time; multiple authors
	// provide information on exponential larval growth. This combines to the following intake estimates:

	// worker honey intake; estimated growth rate based on Bishop (1961) and data of Brouwers&Beetsma (1987)
	s.nurseCons.HoneyWorkerLarva[0] = 0.0036 * s.nurseCons.HWLtotal // <1% of total intake on this day
	s.nurseCons.HoneyWorkerLarva[1] = 0.0091 * s.nurseCons.HWLtotal // +-1% of total intake on this day
	s.nurseCons.HoneyWorkerLarva[2] = 0.0288 * s.nurseCons.HWLtotal // +-3% of total intake on this day
	s.nurseCons.HoneyWorkerLarva[3] = 0.1953 * s.nurseCons.HWLtotal // +-20% of total intake on this day
	s.nurseCons.HoneyWorkerLarva[4] = 0.5498 * s.nurseCons.HWLtotal // +-55% of total intake on this day
	s.nurseCons.HoneyWorkerLarva[5] = 0.2134 * s.nurseCons.HWLtotal // +-21% of total intake on this day
	// worker pollen intake; estimated growth rate based on Bishop (1961) and data of Brouwers&Beetsma (1987)
	s.nurseCons.PollenWorkerLarva[0] = 0.0148 * s.nurseCons.PWLtotal // +-1.5% of total intake on this day
	s.nurseCons.PollenWorkerLarva[1] = 0.0454 * s.nurseCons.PWLtotal // +-4.5% of total intake on this day
	s.nurseCons.PollenWorkerLarva[2] = 0.1320 * s.nurseCons.PWLtotal // +-13% of total intake on this day
	s.nurseCons.PollenWorkerLarva[3] = 0.3905 * s.nurseCons.PWLtotal // +-39% of total intake on this day
	s.nurseCons.PollenWorkerLarva[4] = 0.3299 * s.nurseCons.PWLtotal // +-33% of total intake on this day
	s.nurseCons.PollenWorkerLarva[5] = 0.0874 * s.nurseCons.PWLtotal // +-9% of total intake on this day

	// drone honey intake; estimated from growth relative to worker larvae and data of Matsuka et al. (1973)
	s.nurseCons.HoneyDroneLarva[0] = 0.0024 * s.nurseCons.HDLtotal // <1% of total intake on this day
	s.nurseCons.HoneyDroneLarva[1] = 0.0049 * s.nurseCons.HDLtotal // <1% of total intake on this day
	s.nurseCons.HoneyDroneLarva[2] = 0.0229 * s.nurseCons.HDLtotal // +-2% of total intake on this day
	s.nurseCons.HoneyDroneLarva[3] = 0.0697 * s.nurseCons.HDLtotal // +-7% of total intake on this day
	s.nurseCons.HoneyDroneLarva[4] = 0.3303 * s.nurseCons.HDLtotal // +-33% of total intake on this day
	s.nurseCons.HoneyDroneLarva[5] = 0.4943 * s.nurseCons.HDLtotal // +-50% of total intake on this day
	s.nurseCons.HoneyDroneLarva[6] = 0.0755 * s.nurseCons.HDLtotal // +-8% of total intake on this day
	// drone pollen intake; estimated from growth relative to worker larvae and data of Matsuka et al. (1973)
	s.nurseCons.PollenDroneLarva[0] = 0.0060 * s.nurseCons.PDLtotal // <1% of total intake on this day
	s.nurseCons.PollenDroneLarva[1] = 0.0253 * s.nurseCons.PDLtotal // +-2.5% of total intake on this day
	s.nurseCons.PollenDroneLarva[2] = 0.0707 * s.nurseCons.PDLtotal // +-7% of total intake on this day
	s.nurseCons.PollenDroneLarva[3] = 0.1927 * s.nurseCons.PDLtotal // +-20% of total intake on this day
	s.nurseCons.PollenDroneLarva[4] = 0.3923 * s.nurseCons.PDLtotal // +-40% of total intake on this day
	s.nurseCons.PollenDroneLarva[5] = 0.2637 * s.nurseCons.PDLtotal // +-25% of total intake on this day
	s.nurseCons.PollenDroneLarva[6] = 0.0493 * s.nurseCons.PDLtotal // +-5% of total intake on this day

	s.nurseParams = ecs.GetResource[params.NursingRework](w)
	s.nGlobals = ecs.GetResource[globals.NursingGlobals](w)

	s.nGlobals.SufficientNurses = true                     // assume sufficient nurses at the beginning of the simulation due to winter bees
	s.nGlobals.NurseAgeMax = s.nurseParams.NurseAgeCeiling // initialize with nurse max age from params

	s.foragerFilter = s.foragerFilter.New(w)
	query := s.foragerFilter.Query()

	// adds winterbee characteristic here if enabled
	for query.Next() {
		act := query.Get()
		if s.nurseParams.Winterbees {
			act.Winterbee = true
		} else {
			act.Winterbee = false
		}
	}
	s.oldNurseParams = ecs.GetResource[params.Nursing](w)
	if s.nurseParams.Winterbees {
		s.oldNurseParams.Winterbees = true
	}
}

func (s *InitNbeecs) Update(w *ecs.World) {}

func (s *InitNbeecs) Finalize(w *ecs.World) {}
