package policy

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
)

const PPOKind = "combat_ppo_v1"

type PPOFile struct {
	MovementOptions         *MovementOptionsFile         `json:"movement_options,omitempty"`
	DiagnosticWideGate      *DiagnosticWideGateFile      `json:"diagnostic_wide_gate_probe,omitempty"`
	WideAim                 *WideAimFile                 `json:"wide_aim,omitempty"`
	DiagnosticAnchorProbe   *DiagnosticAnchorProbeFile   `json:"diagnostic_anchor_probe,omitempty"`
	CombatExecution         string                       `json:"combat_execution_contract,omitempty"`
	Kind                    string                       `json:"kind"`
	Features                string                       `json:"feature_version"`
	Actor                   []DenseLayer                 `json:"actor"`
	Value                   []DenseLayer                 `json:"value"`
	LogStd                  [4]float64                   `json:"log_std"`
	SamplingSeed            int64                        `json:"sampling_seed"`
	Deterministic           bool                         `json:"deterministic"`
	Memory                  *GRUFile                     `json:"memory,omitempty"`
	Attention               *AttentionFile               `json:"attention,omitempty"`
	EntityAttention         *EntityAttentionFile         `json:"entity_attention,omitempty"`
	WeaponHead              string                       `json:"weapon_head,omitempty"`
	TargetHead              string                       `json:"target_head,omitempty"`
	AimModeHead             string                       `json:"aim_mode_head,omitempty"`
	SpatialAim              *SpatialAimFile              `json:"spatial_aim,omitempty"`
	SharedTarget            *SpatialAimFile              `json:"shared_target,omitempty"`
	WeaponStateResidual     *SpatialAimFile              `json:"weapon_state_residual,omitempty"`
	WeaponExploration       *WeaponExplorationFile       `json:"weapon_exploration,omitempty"`
	SampledMotionAim        *SpatialAimFile              `json:"sampled_motion_aim,omitempty"`
	FineWeaponAim           *SpatialAimFile              `json:"fine_weapon_aim,omitempty"`
	MotorResidual           *SpatialAimFile              `json:"motor_residual,omitempty"`
	ConditionalFire         *SpatialAimFile              `json:"conditional_fire,omitempty"`
	WeaponFireResidual      *SpatialAimFile              `json:"weapon_fire_residual,omitempty"`
	MemoryRecovery          *SpatialAimFile              `json:"memory_recovery,omitempty"`
	MemoryRouteMovement     *SpatialAimFile              `json:"memory_route_movement,omitempty"`
	TargetSampling          *TargetSamplingFile          `json:"target_sampling,omitempty"`
	MovementInertia         *MovementInertiaFile         `json:"movement_inertia,omitempty"`
	ExecutionMode           string                       `json:"execution_mode,omitempty"`
	GeometryAimRanker       *GeometryAimRankerFile       `json:"geometry_aim_ranker,omitempty"`
	GeometryAimExplore      *GeometryAimExploreFile      `json:"geometry_aim_exploration,omitempty"`
	ActionDistribution      string                       `json:"action_distribution,omitempty"`
	AimCandidateHead        *AimCandidateFile            `json:"aim_candidate_head,omitempty"`
	DiagnosticAimProbe      *DiagnosticAimProbeFile      `json:"diagnostic_joint_aim_probe,omitempty"`
	DiagnosticMovementProbe *DiagnosticMovementProbeFile `json:"diagnostic_movement_probe,omitempty"`
	DiagnosticContinuation  *DiagnosticContinuationFile  `json:"diagnostic_continuation_probe,omitempty"`
	DiagnosticWeaponProbe   *DiagnosticWeaponProbeFile   `json:"diagnostic_weapon_probe,omitempty"`
}

// Latent-space log probability is used for PPO ratios: the fixed tanh map's
// Jacobian cancels. Quantization/guards belong to environment execution.
type Sample struct {
	MovementOption    *MovementOptionSample         `json:"movement_option,omitempty"`
	WideAim           *WideAimSample                `json:"wide_aim,omitempty"`
	AnchorProbe       *DiagnosticAnchorSample       `json:"anchor_probe,omitempty"`
	Version           string                        `json:"version"`
	SamplingSeed      int64                         `json:"sampling_seed"`
	Latent            [4]float64                    `json:"latent"`
	Attack            bool                          `json:"attack"`
	Vertical          int                           `json:"vertical"`
	Weapon            int                           `json:"weapon,omitempty"`
	Target            int                           `json:"target,omitempty"`
	AimMode           int                           `json:"aim_mode,omitempty"`
	LogProbability    float64                       `json:"log_probability"`
	Value             float64                       `json:"value"`
	Memory            *MemorySample                 `json:"memory,omitempty"`
	AimRanking        *GeometryAimRankSample        `json:"aim_ranking,omitempty"`
	AimExploration    *GeometryAimExploreSample     `json:"aim_exploration,omitempty"`
	AimCandidate      *AimCandidateSample           `json:"aim_candidate,omitempty"`
	MovementProbe     *DiagnosticMovementSample     `json:"movement_probe,omitempty"`
	ContinuationProbe *DiagnosticContinuationSample `json:"continuation_probe,omitempty"`
	WeaponProbe       *DiagnosticWeaponSample       `json:"weapon_probe,omitempty"`
}
type PPO struct {
	movementOption         movementOptionState
	file                   PPOFile
	actor, critic          *MLP
	version                string
	rng                    *rand.Rand
	last                   *Sample
	memory                 memoryState
	lastAction             *Action
	lastWeaponDistribution []float64
	continuationStarted    bool
}

func LoadPPO(path string) (*PPO, error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return nil, e
	}
	if len(b) > MaxModelBytes {
		return nil, fmt.Errorf("PPO file too large")
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	var f PPOFile
	if e = d.Decode(&f); e != nil {
		return nil, e
	}
	if d.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("trailing PPO data")
	}
	if f.Kind != PPOKind || (f.Features != FeatureVersion && f.Features != AimFeatureVersion && f.Features != BBoxFeatureVersion && f.Features != TypedFeatureVersion && f.Features != RecoilFeatureVersion && f.Features != WeaponFeatureVersion && f.Features != TargetFeatureVersion && f.Features != NavigationFeatureVersion && f.Features != ThreatFeatureVersion && !equippedPrefixFeatures(f.Features)) || f.SamplingSeed < 0 {
		return nil, fmt.Errorf("invalid PPO header")
	}
	if e = validateExecutionMode(f); e != nil {
		return nil, e
	}
	if _, e = CombatExecutionContract(f.CombatExecution); e != nil {
		return nil, e
	}
	if e = validateAimCandidates(f); e != nil {
		return nil, e
	}
	if e = validateMovementOptions(f); e != nil {
		return nil, e
	}
	if e = validateWideAim(f); e != nil {
		return nil, e
	}
	if e = validateDiagnosticMovementProbe(f); e != nil {
		return nil, e
	}
	if e = validateDiagnosticWeaponProbe(f); e != nil {
		return nil, e
	}
	if e = validateDiagnosticContinuation(f); e != nil {
		return nil, e
	}
	if e = validateDiagnosticAnchorProbe(f); e != nil {
		return nil, e
	}
	if e = validateDiagnosticWideGate(f); e != nil {
		return nil, e
	}
	outputs := 8
	if f.WeaponHead != "" {
		if f.WeaponHead != WeaponHeadVersion || (f.Features != WeaponFeatureVersion && f.Features != TargetFeatureVersion && f.Features != NavigationFeatureVersion && f.Features != ThreatFeatureVersion && !equippedPrefixFeatures(f.Features)) || f.EntityAttention != nil {
			return nil, fmt.Errorf("invalid PPO weapon contract")
		}
		outputs += len(weaponNames)
	}
	if f.TargetHead != "" {
		if f.TargetHead != TargetHeadVersion || (f.Features != TargetFeatureVersion && f.Features != NavigationFeatureVersion && f.Features != ThreatFeatureVersion && !equippedPrefixFeatures(f.Features)) || f.WeaponHead != WeaponHeadVersion || f.EntityAttention != nil {
			return nil, fmt.Errorf("invalid PPO target contract")
		}
		outputs = TargetOutputWidth
	} else if f.Features == TargetFeatureVersion || f.Features == NavigationFeatureVersion || f.Features == ThreatFeatureVersion || equippedPrefixFeatures(f.Features) {
		return nil, fmt.Errorf("target features require target head")
	}
	if f.AimModeHead != "" {
		if f.AimModeHead != PrecisionHeadVersion || f.TargetHead != TargetHeadVersion {
			return nil, fmt.Errorf("invalid PPO precision contract")
		}
		outputs = PrecisionOutputWidth
	}
	if e = validateFeatureLayers(f.Actor, outputs, f.Features); e != nil {
		return nil, e
	}
	if f.SpatialAim != nil && f.AimModeHead != PrecisionHeadVersion {
		return nil, fmt.Errorf("spatial aim requires precision head")
	}
	if e = validateSpatialAim(f.SpatialAim); e != nil {
		return nil, e
	}
	if e = validateSharedTarget(f); e != nil {
		return nil, e
	}
	if e = validateWeaponStateResidual(f); e != nil {
		return nil, e
	}
	if e = validateWeaponExploration(f); e != nil {
		return nil, e
	}
	if e = validateSampledMotionAim(f); e != nil {
		return nil, e
	}
	if e = validateFineWeaponAim(f); e != nil {
		return nil, e
	}
	if e = validateMotorResidual(f); e != nil {
		return nil, e
	}
	if e = validateConditionalFire(f); e != nil {
		return nil, e
	}
	if e = validateMemoryRecovery(f); e != nil {
		return nil, e
	}
	if e = validateMemoryRouteMovement(f); e != nil {
		return nil, e
	}
	if e = validateTargetSampling(f); e != nil {
		return nil, e
	}
	if e = validateMovementInertia(f); e != nil {
		return nil, e
	}
	if e = validateFeatureLayers(f.Value, 1, f.Features); e != nil {
		return nil, e
	}
	if e = validateMemory(f.Memory, f.Actor, f.Value); e != nil {
		return nil, e
	}
	if e = validateAttention(f.Attention, f.Memory, f.Actor, f.Value); e != nil {
		return nil, e
	}
	if e = validateEntityAttention(f.EntityAttention, f); e != nil {
		return nil, e
	}
	for _, s := range f.LogStd {
		if math.IsNaN(s) || math.IsInf(s, 0) || s < -8 || s > 1 {
			return nil, fmt.Errorf("invalid PPO standard deviation")
		}
	}
	canonical := f
	canonical.SamplingSeed = 0
	canonical.Deterministic = false
	data, _ := json.Marshal(canonical)
	h := sha256.Sum256(data)
	p := &PPO{file: f, version: "ppo:" + hex.EncodeToString(h[:]), rng: rand.New(rand.NewSource(f.SamplingSeed))}
	p.actor = &MLP{file: MLPFile{Features: f.Features, Layers: f.Actor}}
	p.critic = &MLP{file: MLPFile{Features: f.Features, Layers: f.Value}}
	return p, nil
}
func (p *PPO) Version() string        { return p.version }
func (p *PPO) FeatureVersion() string { return p.file.Features }
func (p *PPO) UsesMemoryRoutes() bool { return p.file.Features == MemoryRouteFeatureVersion }
func (p *PPO) UsesThreatMemory() bool {
	return p.file.Features == ThreatFeatureVersion || equippedPrefixFeatures(p.file.Features)
}
func (p *PPO) WeaponHeadVersion() string  { return p.file.WeaponHead }
func (p *PPO) SamplingSeed() int64        { return p.file.SamplingSeed }
func (p *PPO) ActionDistribution() string { return p.file.ActionDistribution }
func (p *PPO) IsDiagnosticAimProbe() bool { return p.file.DiagnosticAimProbe != nil }
func (p *PPO) IsDiagnosticCombatProbe() bool {
	return p.file.DiagnosticWideGate != nil || p.IsDiagnosticAimProbe() || p.IsDiagnosticAnchorProbe() || p.file.DiagnosticMovementProbe != nil || p.file.DiagnosticContinuation != nil || p.file.DiagnosticWeaponProbe != nil
}

// IsStochastic reports eligibility for the standard full-head PPO sampler.
// Selective inference modes retain randomness but cannot produce PPO rollouts.
func (p *PPO) IsStochastic() bool {
	return !p.file.Deterministic && p.file.ExecutionMode == "" && !p.IsDiagnosticCombatProbe()
}
func (p *PPO) LastSample() *Sample { return p.last }
func (p *PPO) IsRecurrent() bool   { return p.file.Memory != nil || p.file.Attention != nil }
func (p *PPO) MemoryVersion() string {
	if p.file.Attention != nil {
		return AttentionVersion
	}
	if p.file.Memory != nil {
		return GRUVersion
	}
	return ""
}
func (p *PPO) Value(o Observation) (float64, error) {
	if p.file.EntityAttention != nil {
		_, v, _, e := p.memoryRaw(o, nil)
		return v, e
	}
	if p.IsRecurrent() {
		_, v, _, e := p.memoryRaw(o, p.beforeMemory(o))
		return v, e
	}
	x, e := p.critic.Raw(o)
	if e != nil {
		return 0, e
	}
	return x[0], nil
}
func softplus(x float64) float64 { return math.Max(x, 0) + math.Log1p(math.Exp(-math.Abs(x))) }
func (p *PPO) Review(o Observation, s Sample) (Action, float64, float64, error) {
	if err := p.validateContinuationSample(o, s); err != nil {
		return Action{}, 0, 0, err
	}
	if err := p.validateMovementSample(o.Identity.Frame, s); err != nil {
		return Action{}, 0, 0, err
	}
	if !p.file.DiagnosticWeaponProbe.active(o.Identity.Frame) && s.WeaponProbe != nil {
		return Action{}, 0, 0, fmt.Errorf("unexpected weapon probe receipt")
	}
	if s.Version != p.version || s.Vertical < 0 || s.Vertical > 2 {
		return Action{}, 0, 0, fmt.Errorf("PPO sample version/category")
	}
	if p.file.WeaponHead == "" && s.Weapon != 0 {
		return Action{}, 0, 0, fmt.Errorf("weapon sample on legacy policy")
	}
	if p.file.TargetHead == "" && s.Target != 0 {
		return Action{}, 0, 0, fmt.Errorf("target sample on legacy policy")
	}
	if s.AimMode < 0 || s.AimMode > 1 || (p.file.AimModeHead == "" && s.AimMode != 0) {
		return Action{}, 0, 0, fmt.Errorf("invalid aim mode sample")
	}
	x, value, _, e := p.memoryRaw(o, s.Memory)
	if e != nil {
		return Action{}, 0, 0, e
	}
	x, e = p.spatialRaw(o, x)
	if e != nil {
		return Action{}, 0, 0, e
	}
	x, e = p.weaponStateRaw(o, x)
	if e != nil {
		return Action{}, 0, 0, e
	}
	x, e = p.weaponExplorationRaw(o, x)
	if e != nil {
		return Action{}, 0, 0, e
	}
	x, e = p.motorRaw(o, x)
	if e != nil {
		return Action{}, 0, 0, e
	}
	x, e = p.memoryRecoveryRaw(o, x)
	if e != nil {
		return Action{}, 0, 0, e
	}
	x, e = p.memoryRouteMovementRaw(o, x)
	if e != nil {
		return Action{}, 0, 0, e
	}
	x, e = p.movementInertiaRaw(o, x)
	if e != nil {
		return Action{}, 0, 0, e
	}
	lp := 0.0
	means := [4]float64{x[0], x[1], x[2], x[3]}
	if p.file.TargetHead != "" {
		probs, err := p.targetSamplingLogProbabilities(o, x[TargetLogitOffset:TargetAimOffset])
		if err != nil {
			return Action{}, 0, 0, err
		}
		if s.Target < 0 || s.Target >= len(probs) || math.IsInf(probs[s.Target], -1) {
			return Action{}, 0, 0, fmt.Errorf("unavailable target sample")
		}
		means, err = targetMeans(x[:TargetOutputWidth], s.Target)
		if err != nil {
			return Action{}, 0, 0, err
		}
		lp += probs[s.Target]
	}
	if p.file.AimModeHead != "" {
		probs, err := precisionLogProbabilities(x, s.Target)
		if err != nil {
			return Action{}, 0, 0, err
		}
		means, err = precisionMeans(x, s.Target, s.AimMode)
		if err != nil {
			return Action{}, 0, 0, err
		}
		lp += probs[s.AimMode]
	}
	shift, optionLP, optionErr := p.reviewMovementOption(o, x, s.MovementOption)
	if optionErr != nil {
		return Action{}, 0, 0, optionErr
	}
	if shift[0] != 0 {
		means[0] += shift[0]
	}
	if shift[1] != 0 {
		means[1] += shift[1]
	}
	lp += optionLP
	means = p.movementProbeMeans(o.Identity.Frame, means)
	for _, z := range s.Latent {
		if math.IsNaN(z) || math.IsInf(z, 0) {
			return Action{}, 0, 0, fmt.Errorf("nonfinite latent")
		}
	}
	means, e = p.sampledMotionAimMeans(o, x, means, [2]float64{s.Latent[0], s.Latent[1]}, s.Target, s.AimMode, s.Vertical)
	if e != nil {
		return Action{}, 0, 0, e
	}
	densityLatent, candidateLP, e := p.jointAimReview(o, s)
	if e != nil {
		return Action{}, 0, 0, e
	}
	lp += candidateLP
	wideLP, e := p.reviewWideAim(o, s)
	if e != nil {
		return Action{}, 0, 0, e
	}
	lp += wideLP
	for i, z := range densityLatent {
		delta := (z - means[i]) / math.Exp(p.file.LogStd[i])
		lp += -.5*delta*delta - p.file.LogStd[i] - .5*math.Log(2*math.Pi)
	}
	fireLogit, e := p.conditionalFireLogit(o, x[4], s)
	if e != nil {
		return Action{}, 0, 0, e
	}
	if s.WideAim != nil && (s.WideAim.FireUniform < math.Exp(-softplus(-fireLogit))) != s.Attack {
		return Action{}, 0, 0, fmt.Errorf("wide conditional fire receipt differs")
	}
	if p.file.DiagnosticWeaponProbe.active(o.Identity.Frame) && (s.WeaponProbe == nil ||
		(s.WeaponProbe.FireUniform < math.Exp(-softplus(-fireLogit))) != s.Attack) {
		return Action{}, 0, 0, fmt.Errorf("weapon probe conditional fire receipt differs")
	}
	if s.Attack {
		lp -= softplus(-fireLogit)
	} else {
		lp -= softplus(fireLogit)
	}
	max := math.Max(x[5], math.Max(x[6], x[7]))
	sum := 0.0
	for _, v := range x[5:8] {
		sum += math.Exp(v - max)
	}
	lp += x[5+s.Vertical] - max - math.Log(sum)
	a := Action{Version: ActionVersion, Identity: o.Identity, Forward: math.Tanh(s.Latent[0]), Side: math.Tanh(s.Latent[1]), YawDelta: 180 * math.Tanh(s.Latent[2]), PitchDelta: 180 * math.Tanh(s.Latent[3]), Attack: s.Attack, Vertical: []string{"release", "jump", "crouch"}[s.Vertical]}
	if s.AimMode == 1 {
		a.AimMode = s.AimMode
		a.YawDelta = PrecisionFineDegrees * math.Tanh(s.Latent[2])
		a.PitchDelta = PrecisionFineDegrees * math.Tanh(s.Latent[3])
	}
	if p.file.TargetHead != "" && s.Target > 0 {
		enemy := TargetEnemies(o)[s.Target-1]
		a.TargetEntity = enemy.ID
		if enemy.Track != nil {
			a.TargetTrack = *enemy.Track
		}
	}
	if p.file.WeaponHead != "" {
		probs, err := weaponLogProbabilities(o, x[8:20])
		if err != nil {
			return Action{}, 0, 0, err
		}
		probs, err = p.reviewWeaponProbe(o, s, probs)
		if err != nil {
			return Action{}, 0, 0, err
		}
		if s.Weapon < 0 || s.Weapon >= len(probs) || math.IsInf(probs[s.Weapon], -1) {
			return Action{}, 0, 0, fmt.Errorf("unavailable weapon sample")
		}
		lp += probs[s.Weapon]
		a.Weapon = weaponNames[s.Weapon]
	}
	a, e = p.applyAnchorReceipt(o, s, a)
	if e != nil {
		return Action{}, 0, 0, e
	}
	_, e = Command(o, a, [3]int16{})
	return a, lp, value, e
}
func (p *PPO) Decide(o Observation) (Action, error) {
	return p.decide(o, nil)
}

// DecideWithTarget keeps the full observation and evaluates the aim head for
// a specific visible target. Ordinary decisions continue to sample a target.
func (p *PPO) DecideWithTarget(o Observation, target *TargetIntent) (Action, error) {
	return p.decide(o, target)
}

func (p *PPO) decide(o Observation, target *TargetIntent) (Action, error) {
	if p.IsRecurrent() && p.memory.valid && p.memory.identity == o.Identity && p.lastAction != nil {
		return *p.lastAction, nil
	}
	if err := p.beginContinuation(o); err != nil {
		return Action{}, err
	}
	p.lastWeaponDistribution = nil
	p.last = nil
	before := p.beforeMemory(o)
	x, _, after, e := p.memoryRaw(o, before)
	if e != nil {
		return Action{}, e
	}
	x, e = p.spatialRaw(o, x)
	if e != nil {
		return Action{}, e
	}
	x, e = p.weaponStateRaw(o, x)
	if e != nil {
		return Action{}, e
	}
	x, e = p.weaponExplorationRaw(o, x)
	if e != nil {
		return Action{}, e
	}
	x, e = p.motorRaw(o, x)
	if e != nil {
		return Action{}, e
	}
	x, e = p.memoryRecoveryRaw(o, x)
	if e != nil {
		return Action{}, e
	}
	x, e = p.memoryRouteMovementRaw(o, x)
	if e != nil {
		return Action{}, e
	}
	x, e = p.movementInertiaRaw(o, x)
	if e != nil {
		return Action{}, e
	}
	s := Sample{Version: p.version, SamplingSeed: p.file.SamplingSeed, Memory: before}
	means := [4]float64{x[0], x[1], x[2], x[3]}
	if p.file.TargetHead != "" {
		probs, err := p.targetSamplingLogProbabilities(o, x[TargetLogitOffset:TargetAimOffset])
		if err != nil {
			return Action{}, err
		}
		s.Target = selectExecutionTarget(probs, p.rng, p.file.Deterministic, greedyExecutionCategories(p.file.ExecutionMode))
		if target != nil && SameLife(o.Identity, target.Identity) && target.Identity.Frame+1 == o.Identity.Frame {
			for i, enemy := range TargetEnemies(o) {
				if enemy.ID == target.Entity && enemy.Track != nil && *enemy.Track == target.Track && !math.IsInf(probs[i+1], -1) {
					s.Target = i + 1
					break
				}
			}
		}
		means, err = targetMeans(x[:TargetOutputWidth], s.Target)
		if err != nil {
			return Action{}, err
		}
	}
	if p.file.AimModeHead != "" {
		probs, err := precisionLogProbabilities(x, s.Target)
		if err != nil {
			return Action{}, err
		}
		s.AimMode = selectExecutionAimMode(probs[:], p.rng, p.file.Deterministic, greedyExecutionCategories(p.file.ExecutionMode))
		means, err = precisionMeans(x, s.Target, s.AimMode)
		if err != nil {
			return Action{}, err
		}
	}
	optionReceipt, optionState, optionErr := p.prepareMovementOption(o, x)
	if optionErr != nil {
		return Action{}, optionErr
	}
	s.MovementOption = optionReceipt
	if optionReceipt != nil {
		shift := p.file.MovementOptions.Shifts[optionReceipt.Choice]
		if shift[0] != 0 {
			means[0] += shift[0]
		}
		if shift[1] != 0 {
			means[1] += shift[1]
		}
	}
	means = p.movementProbeMeans(o.Identity.Frame, means)
	verticalAim := p.file.SampledMotionAim != nil && p.file.SampledMotionAim.Version != SampledMotionAimVersion
	var noise [4]float64
	for i := range s.Latent {
		if i == 2 && !verticalAim {
			means, e = p.sampledMotionAimMeans(o, x, means, [2]float64{s.Latent[0], s.Latent[1]}, s.Target, s.AimMode, 0)
			if e != nil {
				return Action{}, e
			}
		}
		s.Latent[i] = means[i]
		if !p.file.Deterministic {
			noise[i] = math.Exp(p.file.LogStd[i]) * p.rng.NormFloat64()
			s.Latent[i] += noise[i]
		}
	}
	s.Attack = x[4] >= 0
	// Preserve the legacy draw position even though conditional fire is decided
	// after vertical, weapon and the final sampled-motion aim are known.
	fireUniform := 0.0
	s.Vertical = 0
	for i := 1; i < 3; i++ {
		if x[5+i] > x[5+s.Vertical] {
			s.Vertical = i
		}
	}
	if !p.file.Deterministic {
		fireUniform = p.rng.Float64()
		s.Attack = fireUniform < math.Exp(-softplus(-x[4]))
		max := math.Max(x[5], math.Max(x[6], x[7]))
		sum := 0.0
		for _, v := range x[5:8] {
			sum += math.Exp(v - max)
		}
		u := p.rng.Float64() * sum
		for i, v := range x[5:8] {
			u -= math.Exp(v - max)
			if u <= 0 {
				s.Vertical = i
				break
			}
		}
	}
	var weaponSource, weaponApplied []float64
	weaponUniform := 0.0
	if p.file.WeaponHead != "" {
		probs, err := weaponProbabilities(o, x[8:20])
		if err != nil {
			return Action{}, err
		}
		if p.file.DiagnosticWeaponProbe.active(o.Identity.Frame) {
			weaponSource = append([]float64(nil), probs...)
		}
		probs, err = p.weaponProbeProbabilities(o, s.Target, probs)
		if err != nil {
			return Action{}, err
		}
		weaponApplied = probs
		if p.file.Deterministic {
			for i, probability := range probs {
				if probability > probs[s.Weapon] {
					s.Weapon = i
				}
			}
		} else {
			weaponUniform = p.rng.Float64()
			u := weaponUniform
			for i, probability := range probs {
				if probability == 0 {
					continue
				}
				s.Weapon = i
				u -= probability
				if u <= 0 {
					break
				}
			}
		}
	}
	if verticalAim {
		// Draw noises in legacy order, then finalize aim with selected vertical.
		// Add the stored noise to the final mean once, avoiding subtract/add drift.
		means, e = p.sampledMotionAimMeans(o, x, means, [2]float64{s.Latent[0], s.Latent[1]}, s.Target, s.AimMode, s.Vertical)
		if e != nil {
			return Action{}, e
		}
		s.Latent[2], s.Latent[3] = means[2]+noise[2], means[3]+noise[3]
	}
	if e = p.exploreGeometryAim(o, &s); e != nil {
		return Action{}, e
	}
	if e = p.rankGeometryAim(o, &s); e != nil {
		return Action{}, e
	}
	if e = p.selectJointAim(o, &s); e != nil {
		return Action{}, e
	}
	if e = p.selectWideAim(o, &s, fireUniform); e != nil {
		return Action{}, e
	}
	if p.file.ConditionalFire != nil || p.file.ExecutionMode == ExecutionGreedyTargetModeFire {
		fireLogit, err := p.conditionalFireLogit(o, x[4], s)
		if err != nil {
			return Action{}, err
		}
		s.Attack = fireLogit >= 0
		if !p.file.Deterministic && p.file.ExecutionMode != ExecutionGreedyTargetModeFire {
			s.Attack = fireUniform < math.Exp(-softplus(-fireLogit))
		}
	}
	if probe := p.file.DiagnosticMovementProbe; probe.active(o.Identity.Frame) {
		s.MovementProbe = &DiagnosticMovementSample{Version: probe.Version, Frame: o.Identity.Frame,
			MeanShift: append([]float64(nil), probe.MeanShift...), GaussianNoise: append([]float64(nil), noise[:]...), FireUniform: fireUniform}
	}
	if probe := p.file.DiagnosticWeaponProbe; probe.active(o.Identity.Frame) {
		s.WeaponProbe = &DiagnosticWeaponSample{Version: probe.Version, Frame: probe.Frame, Mode: probe.Mode,
			SourceProbabilities: weaponSource, AppliedProbabilities: append([]float64(nil), weaponApplied...),
			WeaponUniform: weaponUniform, FireUniform: fireUniform, GaussianNoise: append([]float64(nil), noise[:]...)}
	}
	if probe := p.file.DiagnosticContinuation; probe != nil && o.Identity.Frame >= probe.Frame {
		s.ContinuationProbe = &DiagnosticContinuationSample{Version: probe.Version, Frame: probe.Frame,
			Seed: probe.Seed, Reset: o.Identity.Frame == probe.Frame,
			GaussianNoise: append([]float64(nil), noise[:]...), FireUniform: fireUniform}
	}
	s.AnchorProbe, e = p.anchorReceipt(o, s)
	if e != nil {
		return Action{}, e
	}
	a, lp, value, e := p.Review(o, s)
	if e != nil {
		return Action{}, e
	}
	s.LogProbability, s.Value = lp, value
	p.movementOption = optionState
	if p.IsRecurrent() {
		p.memory = memoryState{identity: o.Identity, actor: after.Actor, value: after.Value, position: after.Position, valid: true}
		p.lastAction = &a
	}
	if !p.file.Deterministic {
		p.last = &s
	}
	p.lastWeaponDistribution = append([]float64(nil), weaponApplied...)
	return a, nil
}

// LastWeaponDistribution exposes the already-computed distribution for offline
// distillation. It neither samples again nor advances policy memory.
func (p *PPO) LastWeaponDistribution() []float64 {
	return append([]float64(nil), p.lastWeaponDistribution...)
}
