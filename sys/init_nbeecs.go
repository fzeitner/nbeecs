package sys

import (
	"github.com/fzeitner/nbeecs/comp"
	"github.com/fzeitner/nbeecs/enum/activity"
	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"
	"math/rand/v2"

	"github.com/mlange-42/ark-tools/resource"
	"github.com/mlange-42/ark/ecs"
)

// InitNbeecs initializes and adds the resources
// necessary to run nbeecs.
type InitNbeecs struct {
	nGlobals       *globals.NursingGlobals
	nurseCons      *params.ConsumptionRework
	nurseParams    *params.NursingRework
	oldNurseParams *params.Nursing

	foragersFilter *ecs.Filter0
	actAdder       *ecs.Map1[comp.ActivityEtox]
	source         rand.Source
}

func (s *InitNbeecs) Initialize(w *ecs.World) {
	// nbeecs consumption changes to larvae get initializd here
	s.nurseCons = ecs.GetResource[params.ConsumptionRework](w)
	// assume total honey need of 65.4 mg based on Rortais et al. 2005 and original BEEHAVE, but spread throughout the different stages
	// of development. Brouwers & Beetsma 1987 show the sugar and protein content of jelly provided to different larvae over time; multiple authors
	// provide information on exponential larval growth. This combines to the following intake estimates:

	// worker honey intake; estimated growth rate based on Bishop (1961) and data of Brouwers&Beetsma (1987)
	s.nurseCons.HoneyWorkerLarva[0] = 0.0036 * s.nurseCons.HWLtotal // <1% of total intake on this day, estimate based on Brouwers&Beetsma (1987), Bishop (1961) and scientific guess of total amount necessary
	s.nurseCons.HoneyWorkerLarva[1] = 0.0091 * s.nurseCons.HWLtotal // +-1% of total intake on this day, estimate based on Brouwers&Beetsma (1987), Bishop (1961) and scientific guess of total amount necessary
	s.nurseCons.HoneyWorkerLarva[2] = 0.0288 * s.nurseCons.HWLtotal // +-3% of total intake on this day, estimate based on Brouwers&Beetsma (1987), Bishop (1961) and scientific guess of total amount necessary
	s.nurseCons.HoneyWorkerLarva[3] = 0.1953 * s.nurseCons.HWLtotal // +-20% of total intake on this day, estimate based on Brouwers&Beetsma (1987), Bishop (1961) and scientific guess of total amount necessary
	s.nurseCons.HoneyWorkerLarva[4] = 0.5498 * s.nurseCons.HWLtotal // +-55% of total intake on this day, estimate based on Brouwers&Beetsma (1987), Bishop (1961) and scientific guess of total amount necessary
	s.nurseCons.HoneyWorkerLarva[5] = 0.2134 * s.nurseCons.HWLtotal // +-21% of total intake on this day, estimate based on Brouwers&Beetsma (1987), Bishop (1961) and scientific guess of total amount necessary
	// worker pollen intake; estimated growth rate based on Bishop (1961) and data of Brouwers&Beetsma (1987)
	s.nurseCons.PollenWorkerLarva[0] = 0.0148 * s.nurseCons.PWLtotal // +-1.5% of total intake on this day, estimate based on Brouwers&Beetsma (1987), Bishop (1961) and scientific guess of total amount necessary
	s.nurseCons.PollenWorkerLarva[1] = 0.0454 * s.nurseCons.PWLtotal // +-4.5% of total intake on this day, estimate based on Brouwers&Beetsma (1987), Bishop (1961) and scientific guess of total amount necessary
	s.nurseCons.PollenWorkerLarva[2] = 0.1320 * s.nurseCons.PWLtotal // +-13% of total intake on this day, estimate based on Brouwers&Beetsma (1987), Bishop (1961) and scientific guess of total amount necessary
	s.nurseCons.PollenWorkerLarva[3] = 0.3905 * s.nurseCons.PWLtotal // +-39% of total intake on this day, estimate based on Brouwers&Beetsma (1987), Bishop (1961) and scientific guess of total amount necessary
	s.nurseCons.PollenWorkerLarva[4] = 0.3299 * s.nurseCons.PWLtotal // +-33% of total intake on this day, estimate based on Brouwers&Beetsma (1987), Bishop (1961) and scientific guess of total amount necessary
	s.nurseCons.PollenWorkerLarva[5] = 0.0874 * s.nurseCons.PWLtotal // +-9% of total intake on this day, estimate based on Brouwers&Beetsma (1987), Bishop (1961) and scientific guess of total amount necessary

	// drone honey intake; estimated from growth relative to worker larvae and data of Matsuka et al. (1973)
	s.nurseCons.HoneyDroneLarva[0] = 0.0024 * s.nurseCons.HDLtotal // <1% of total intake on this day, estimate based on Matsuka et al. (1973) and scientific guess of total amount necessary
	s.nurseCons.HoneyDroneLarva[1] = 0.0049 * s.nurseCons.HDLtotal // <1% of total intake on this day, estimate based on Matsuka et al. (1973) and scientific guess of total amount necessary
	s.nurseCons.HoneyDroneLarva[2] = 0.0229 * s.nurseCons.HDLtotal // +-2% of total intake on this day, estimate based on Matsuka et al. (1973) and scientific guess of total amount necessary
	s.nurseCons.HoneyDroneLarva[3] = 0.0697 * s.nurseCons.HDLtotal // +-7% of total intake on this day, estimate based on Matsuka et al. (1973) and scientific guess of total amount necessary
	s.nurseCons.HoneyDroneLarva[4] = 0.3303 * s.nurseCons.HDLtotal // +-33% of total intake on this day, estimate based on Matsuka et al. (1973) and scientific guess of total amount necessary
	s.nurseCons.HoneyDroneLarva[5] = 0.4943 * s.nurseCons.HDLtotal // +-50% of total intake on this day, estimate based on Matsuka et al. (1973) and scientific guess of total amount necessary
	s.nurseCons.HoneyDroneLarva[6] = 0.0755 * s.nurseCons.HDLtotal // +-8% of total intake on this day, estimate based on Matsuka et al. (1973) and scientific guess of total amount necessary
	// drone pollen intake; estimated from growth relative to worker larvae and data of Matsuka et al. (1973)
	s.nurseCons.PollenDroneLarva[0] = 0.0060 * s.nurseCons.PDLtotal // <1% of total intake on this day, estimate based on Matsuka et al. (1973) and scientific guess of total amount necessary
	s.nurseCons.PollenDroneLarva[1] = 0.0253 * s.nurseCons.PDLtotal // +-2.5% of total intake on this day, estimate based on Matsuka et al. (1973) and scientific guess of total amount necessary
	s.nurseCons.PollenDroneLarva[2] = 0.0707 * s.nurseCons.PDLtotal // +-7% of total intake on this day, estimate based on Matsuka et al. (1973) and scientific guess of total amount necessary
	s.nurseCons.PollenDroneLarva[3] = 0.1927 * s.nurseCons.PDLtotal // +-20% of total intake on this day, estimate based on Matsuka et al. (1973) and scientific guess of total amount necessary
	s.nurseCons.PollenDroneLarva[4] = 0.3923 * s.nurseCons.PDLtotal // +-40% of total intake on this day, estimate based on Matsuka et al. (1973) and scientific guess of total amount necessary
	s.nurseCons.PollenDroneLarva[5] = 0.2637 * s.nurseCons.PDLtotal // +-25% of total intake on this day, estimate based on Matsuka et al. (1973) and scientific guess of total amount necessary
	s.nurseCons.PollenDroneLarva[6] = 0.0493 * s.nurseCons.PDLtotal // +-5% of total intake on this day, estimate based on Matsuka et al. (1973) and scientific guess of total amount necessary

	s.nurseParams = ecs.GetResource[params.NursingRework](w)
	s.nGlobals = ecs.GetResource[globals.NursingGlobals](w)

	s.nGlobals.SufficientNurses = true                     // assume that first stimestep there simply are enough nurses, maybe change at some point
	s.nGlobals.NurseAgeMax = s.nurseParams.NurseAgeCeiling // initialize with baseline nurse max age from params

	statsEtox := globals.PopulationStatsEtox{}
	ecs.AddResource(w, &statsEtox)

	s.source = rand.New(ecs.GetResource[resource.Rand](w))
	s.actAdder = s.actAdder.New(w)
	s.foragersFilter = ecs.NewFilter0(w).With(ecs.C[comp.Age]())

	query := s.foragersFilter.Query()
	toAdd := []ecs.Entity{}

	for query.Next() {
		toAdd = append(toAdd, query.Entity())
	}
	// adds winterbee characteristic here if enabled
	for _, entity := range toAdd {
		if s.nurseParams.Winterbees {
			s.actAdder.Add(entity, &comp.ActivityEtox{Current: activity.Resting, Winterbee: true})
		} else {
			s.actAdder.Add(entity, &comp.ActivityEtox{Current: activity.Resting, Winterbee: false})
		}
	}
}

func (s *InitNbeecs) Update(w *ecs.World) {}

func (s *InitNbeecs) Finalize(w *ecs.World) {}
