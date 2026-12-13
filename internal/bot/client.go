package bot

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand"
	"net"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"q2coopbot/internal/harness"
	"q2coopbot/internal/harness/checkpoint"
	"q2coopbot/internal/policy"
	"q2coopbot/internal/quake"
)

type Client struct {
	campaignClock                           campaignFrameClock
	travelProgress                          CampaignProgress
	visitCoverage                           CampaignCoverage
	travelRecovery                          bool
	travelWall                              campaignWallRecovery
	floorPath                               *campaignFloorPath
	exitWall                                campaignWallRecovery
	finaleReady, finalCinematic             bool
	campaignWon                             bool
	quietTravel                             campaignQuietTravel
	combatPressure                          campaignCombatPressure
	combatControl                           combatControl
	combatCapture                           bool
	planChat                                planChat
	checkpointControl                       string
	checkpointCapturedID                    string
	checkpointHeld                          *checkpoint.CaptureRequest
	checkpointRestore                       *checkpoint.Capture
	checkpointMode                          string
	checkpointSamplingStream                *int64
	checkpointSamplingScope                 string
	checkpointRestored                      bool
	checkpointRestoreErr                    error
	memoryFile                              string
	memorySession                           string
	travelMemory                            *travelMemory
	memoryLoaded                            bool
	memoryWritten                           int
	weaponSwitch                            weaponSwitch
	testProjectileComparison                bool
	testCombatBarrier, testCombatGo         bool
	testSynchronous                         bool
	testHitscanGuardProbe                   bool
	testCombatAdvice                        bool
	combatAdviceHistory                     combatAdviceHistory
	testTeacherVertical                     bool
	testLight                               *int
	testCombatGoFrame                       int
	inventoryWatch                          inventoryWatch
	testWeaponSwitchFixture                 string
	testHandGrenadeArmStart                 int
	testHandGrenadeArm11                    int
	testHandGrenadeArmDone                  bool
	testPairReady, testPairBlasterRequested bool
	sessionConnection                       int
	connection                              int
	sessionObserverCycle                    observerRespawnState
	sessionTransitionRequested              bool
	sessionTransitionAcked                  bool
	sessionReadySent                        bool
	sessionStartFrame                       int
	sessionSetupAt                          time.Time
	sessionDefinition                       *harness.Session
	session                                 *harness.SessionRunner
	sessionPhase                            int
	sessionMap                              string
	sessionGeneration                       int
	sessionPendingMap                       string
	scenarioResultPath                      string
	scenarioTailFrames                      int
	scenarioResultSent                      bool
	scenarioCompletion                      *scenarioCompletion
	scenario                                *harness.Runner
	scenarioPath                            testWalkPath
	conn                                    *net.UDPConn
	address                                 *net.UDPAddr
	seq, serverSeq                          uint32
	serverReliable                          uint32
	qport                                   uint16
	challenge                               int
	connected, begun                        bool
	spawncount                              int
	lastHandshake                           string
	handshakeAt                             time.Time
	decoder                                 *quake.Decoder
	pendingSounds                           []quake.SoundEvent
	pendingExplosions                       []quake.ExplosionEvent
	planner                                 *Planner
	root                                    string
	previous                                quake.UserCmd
	nextMove                                time.Time
	lastFrame                               time.Time
	framePaced                              bool
	gameFrames                              int
	frameReady                              bool
	latestFrame                             int
	firstMoveFrame                          int
	lastMoveFrame                           int
	firstMoveAt                             time.Time
	frameGaps                               int
	suppressedFrames                        int
	frames, moves                           int
	attacks                                 int
	worldFile                               string
	traceFile                               io.Writer
	campaignJournal                         *campaignJournal
	demo                                    *quake.DemoRecorder
	demoErr                                 error
	stopFile                                string
	testPairStopFrame                       int
	name                                    string
	idle                                    bool
	testChangeMap                           string
	testChangeEntry                         string
	testInitialHealth                       int
	testInitialInventory                    []quake.InventoryItem
	testInitialWeapon                       string
	testInvulnerable                        bool
	testChangeAfter                         int
	testRconPassword                        string
	testChangeSent                          bool
	testChangeAt                            time.Time
	testChangeTimedOut                      bool
	testTeleportMap                         string
	testTeleportPosition                    quake.Vec3
	testTeleportSent                        bool
	testTeleportSentFrame                   int
	testTeleportAfterPosition               quake.Vec3
	testTeleportAfterFrames                 int
	testTeleportAfterSent                   bool
	testTeleportAfterSentFrame              int
	testTeleportReturnPosition              quake.Vec3
	testTeleportReturnAfterFrames           int
	testTeleportReturnSent                  bool
	testJumpAfterTeleportFrames             int
	testJumpAgainAfterTeleportFrames        int
	testSpawnMap                            string
	testSpawnClass                          string
	testSpawnPosition                       quake.Vec3
	testSpawnSent                           bool
	testGapStart                            int
	testGapFrames                           int
	testLineCross                           bool
	testHoldPosition                        bool
	testHoldPositionMap                     string
	testCampaignCaptureWindow               *CampaignCaptureWindow
	testWalkTarget                          quake.Vec3
	testWalkRoute                           bool
	testWalkRunIn                           bool
	testWalkThenPlan                        bool
	testWalkPath                            testWalkPath
	testWalkAfterFrames                     int
	testWalkFrames                          int
	testRunInSpeed                          int
	testSetupHoldFrames                     int
	testHideHealthFrames                    []int
	testScenarioFrameOrigin                 int
	testGroundEdgeProbe                     bool
	testDoorProbe                           bool
	testDoorPassProbe                       bool
	testButtonProbe                         bool
	testButtonAutoGoal                      bool
	testDoorPassStarted                     bool
	testLineEntered                         bool
	testLineLeft                            bool
	lastObservedMap                         string
	mapChanges                              int
	beginPending                            string
	beginAt                                 time.Time
	reconnected                             bool
	exitOnReconnect                         bool
	stopOnReconnect                         bool
	strategist                              *Strategist
	tactician                               *Tactician
	seenCommands                            map[string]bool
	duration                                time.Duration
	start                                   time.Time
}

func (c *Client) sendRaw(data []byte) error { _, e := c.conn.WriteToUDP(data, c.address); return e }
func (c *Client) oob(message string) error {
	return c.sendRaw(append([]byte{255, 255, 255, 255}, []byte(message)...))
}
func (c *Client) send(payload []byte, reliable bool) error {
	header := make([]byte, 0, 10+len(payload))
	first := c.seq
	if reliable {
		first |= 0x80000000
	}
	header = binary.LittleEndian.AppendUint32(header, first)
	header = binary.LittleEndian.AppendUint32(header, c.serverSeq|(c.serverReliable<<31))
	header = binary.LittleEndian.AppendUint16(header, c.qport)
	c.seq++
	return c.sendRaw(append(header, payload...))
}
func (c *Client) command(command string) error {
	log.Printf("client command: %s", command)
	c.lastHandshake = command
	c.handshakeAt = time.Now()
	return c.send(append(append([]byte{4}, []byte(command)...), 0), true)
}
func (c *Client) reconnect() error {
	_ = c.command("disconnect")
	newConn, err := net.ListenUDP("udp4", nil)
	if err != nil {
		return err
	}
	oldConn := c.conn
	c.conn = newConn
	c.qport = uint16(rand.Intn(65535) + 1)
	oldConn.Close()
	c.connected = false
	c.reconnected = true
	c.begun = false
	c.frameReady = false
	c.beginPending = ""
	c.firstMoveFrame = -1
	c.lastMoveFrame = -1
	c.seq = 1
	c.serverSeq = 0
	c.serverReliable = 0
	c.previous = quake.UserCmd{}
	c.decoder = quake.NewDecoder()
	c.resetDemoConnection()
	c.pendingSounds = nil
	c.pendingExplosions = nil
	c.seenCommands = map[string]bool{}
	c.lastHandshake = ""
	c.handshakeAt = time.Now()
	c.finaleReady, c.finalCinematic = false, false
	c.planner.jail2YellowSwitchPressed = false
	c.planner.setMap("", c.root)
	// Re-read the persisted rendezvous after clearing the planner. The same
	// map generation may still be active; matching guards reject stale files.
	c.memoryLoaded = false
	log.Printf("full reconnect started")
	return c.oob("getchallenge\n")
}

// A map-change reconnect is a new signon on the existing netchannel. Dropping
// the client here makes the server discard its persistent coop inventory.
func (c *Client) resumeMapSignon() error {
	c.begun, c.frameReady = false, false
	c.reconnected = false
	c.beginPending = ""
	c.firstMoveFrame, c.lastMoveFrame = -1, -1
	c.previous = quake.UserCmd{}
	c.decoder = quake.NewDecoder()
	c.resetDemoConnection()
	c.pendingSounds = nil
	c.pendingExplosions = nil
	c.seenCommands = map[string]bool{}
	c.rememberCampaignFinale()
	c.planner.setMap("", c.root)
	c.memoryLoaded = false
	// Keep connection identity as well as the UDP socket, qport and sequence.
	// Map generations identify the new phase on this same connection.
	log.Printf("map signon resumed on existing UDP channel")
	return c.command("new")
}
func (c *Client) handle(packet []byte) {
	if len(packet) >= 4 && string(packet[:4]) == "\xff\xff\xff\xff" {
		message := string(packet[4:])
		log.Printf("server OOB: %q", strings.TrimSpace(message))
		if strings.Contains(message, "challenge ") && !c.connected {
			re := regexp.MustCompile(`challenge\s+(-?\d+)`)
			m := re.FindStringSubmatch(message)
			if len(m) > 1 {
				c.challenge, _ = strconv.Atoi(m[1])
				_ = c.oob(quake.ConnectRequest(c.qport, c.challenge, c.name))
			}
		}
		if strings.Contains(message, "client_connect") && !c.connected {
			c.connection++
			c.connected = true
			_ = c.command("new")
		}
		return
	}
	if len(packet) < 8 {
		return
	}
	first := binary.LittleEndian.Uint32(packet)
	sequence := first & 0x7fffffff
	if sequence <= c.serverSeq {
		return
	}
	c.serverSeq = sequence
	if first&0x80000000 != 0 {
		c.serverReliable ^= 1
	}
	// Signon has no frame-paced movement packets to carry acknowledgements.
	// A repeated stufftext command can be intentionally ignored below, but
	// its packet still needs an ack so the server can release/retry signon data.
	if c.connected && !c.begun {
		_ = c.send(nil, false)
	}
	payload := packet[8:]
	frames, e := c.decoder.Parse(payload)
	if c.demo != nil {
		if e != nil {
			c.demoErr = fmt.Errorf("decode demo packet: %w", e)
		} else if err := c.demo.Packet(c.decoder, frames); err != nil {
			c.demoErr = fmt.Errorf("record demo: %w", err)
		}
	}
	if e != nil {
		c.decoder.Errors++
		c.decoder.LastError = e.Error()
	}
	if c.decoder.ServerdataSeen {
		c.pendingSounds = nil
		c.pendingExplosions = nil
		c.spawncount = c.decoder.Spawncount
		c.begun = false
		c.frameReady = false
		c.previous = quake.UserCmd{}
		c.firstMoveFrame = -1
		c.lastMoveFrame = -1
		if e == nil && c.decoder.PlayerNumber == 0 && c.combatControl.campaignEvaluation {
			if c.observeCampaignFinale(c.decoder.LevelName) {
				log.Printf("campaign_victory map=boss2 cinematic=end.cin screen=victory.pcx spawncount=%d", c.spawncount)
				return
			}
		} else {
			c.finaleReady, c.finalCinematic = false, false
		}
		c.planner.setMap("", c.root)
		c.weaponSwitch = weaponSwitch{}
		c.inventoryWatch = inventoryWatch{}
		c.testCombatGo = false
		c.seenCommands = map[string]bool{}
		if e == nil && c.decoder.PlayerNumber == 0 && c.combatControl.campaignEvaluation &&
			c.planner.campaignCinematicExpected(c.decoder.LevelName) {
			_ = c.command(fmt.Sprintf("nextserver %d", c.spawncount))
			return
		}
		command := fmt.Sprintf("configstrings %d 0", c.spawncount)
		c.seenCommands["cmd "+command] = true
		_ = c.command(command)
	}
	c.pendingSounds = append(c.pendingSounds, c.decoder.Sounds...)
	c.pendingExplosions = append(c.pendingExplosions, c.decoder.Explosions...)
	for _, f := range frames {
		c.frames++
		c.suppressedFrames += int(f.Suppressed)
		c.lastFrame = time.Now()
		if c.begun {
			c.latestFrame = f.Number
			c.frameReady = true
		}
		s := c.decoder.Snapshot(f)
		s.Explosions = c.pendingExplosions
		c.pendingExplosions = nil
		if len(c.pendingSounds) > 0 {
			s.Sounds = c.pendingSounds
			c.pendingSounds = nil
			c.pendingExplosions = nil
		}
		if c.testButtonAutoGoal && c.testTeleportSent && s.Map == "base2" {
			goal := quake.Vec3{194, 2080, -168}
			s.Teammate = &goal
			s.LastTeammate = &goal
			age := 0
			s.TeammateAgeFrames = &age
		}
		if s.Map != "" {
			if s.Map != c.lastObservedMap {
				if c.lastObservedMap != "" {
					c.mapChanges++
				}
				log.Printf("map observed=%s frame=%d transitions=%d", s.Map, f.Number, c.mapChanges)
				c.lastObservedMap = s.Map
			}
			relativeFrame := f.Number - c.firstMoveFrame
			if c.firstMoveFrame < 0 || c.testGapFrames == 0 || relativeFrame < c.testGapStart || relativeFrame >= c.testGapStart+c.testGapFrames {
				c.planner.testSetupHold = c.testSetupHoldFrames > 0 && s.Map == c.testTeleportMap &&
					(!c.testTeleportSent || c.testScenarioAge(s.Frame) < c.testSetupHoldFrames)
				if (c.testWalkRunIn || c.testWalkThenPlan) && !c.testCombatBarrier && s.Map == c.testTeleportMap &&
					(!c.testTeleportSent || c.testScenarioAge(s.Frame) < c.testWalkAfterFrames+c.testWalkFrames) {
					c.planner.testSetupHold = true
				}
				s = c.maskTestHealth(s)
				if c.checkpointRestore != nil && !c.checkpointRestored {
					if c.checkpointRestoreErr = c.restoreCheckpointSnapshot(s); c.checkpointRestoreErr != nil {
						return
					}
					if !c.checkpointRestored {
						continue
					}
				}
				if c.travelMemorySetupPending(s.Frame) {
					c.decoder.ResetTeammateHistory()
				}
				c.prepareTravelMemory(s)
				returning := c.planner.respawnRegroup != nil
				c.planner.update(s, c.root)
				c.saveTravelMemory(s, returning)
			}
			if c.frames%50 == 0 {
				w := c.planner.World
				log.Printf("frame=%d self=%v teammate=%v goal=%s nav=%s route=%d enemies=%d", f.Number, s.Self, s.Teammate, w.Goal, w.Navigation, len(w.Route), len(s.Enemies))
			}
			if c.worldFile != "" && c.frames%10 == 0 {
				_ = c.writeWorld()
			}
		}
	}
	for _, request := range c.decoder.Commands {
		if c.seenCommands[request] {
			continue
		}
		c.seenCommands[request] = true
		switch {
		case request == "test_combat_go" && c.testCombatBarrier:
			c.beginTestCombat()
		case strings.HasPrefix(request, "test_pair_stop ") && c.testSynchronous && c.testCombatBarrier:
			var frame int
			if _, err := fmt.Sscanf(request, "test_pair_stop %d", &frame); err == nil && frame > c.testCombatGoFrame {
				c.testPairStopFrame = frame
			}
		case request == "changing":
			c.begun = false
			c.beginPending = ""
			c.frameReady = false
			c.firstMoveFrame = -1
			c.lastMoveFrame = -1
			c.seenCommands = map[string]bool{}
			c.rememberCampaignFinale()
			c.planner.setMap("", c.root)
		case request == "reconnect" || request == "server_reconnect":
			if c.exitOnReconnect {
				log.Printf("test client leaving on map reconnect")
				c.stopOnReconnect = true
				return
			}
			if request == "server_reconnect" {
				_ = c.reconnect()
			} else {
				_ = c.resumeMapSignon()
			}
			return
		case strings.HasPrefix(request, "cmd configstrings "), strings.HasPrefix(request, "cmd baselines "):
			_ = c.command(strings.TrimPrefix(request, "cmd "))
		case strings.HasPrefix(request, "precache "):
			parts := strings.Fields(request)
			if len(parts) > 1 {
				c.frameReady = false
				c.nextMove = time.Now()
				if c.reconnected {
					c.beginPending = "begin " + parts[1]
					c.beginAt = time.Now().Add(1500 * time.Millisecond)
					log.Printf("scenario delaying begin after map change")
				} else {
					c.begun = true
					_ = c.command("begin " + parts[1])
				}
			}
		}
	}
}
func (c *Client) writeWorld() error {
	data, e := json.MarshalIndent(c.planner.World, "", "  ")
	if e != nil {
		return e
	}
	return os.WriteFile(c.worldFile, data, 0644)
}

func (c *Client) needsSafetyStop(now time.Time) bool {
	// The isolated lockstep world waits for the outstanding command. A second
	// command before its next frame breaks the one-command/one-tick contract.
	if c.testSynchronous || !c.begun || !c.framePaced || !c.frameReady || c.latestFrame != c.lastMoveFrame ||
		c.planner.World.Updated.IsZero() || now.Sub(c.planner.World.Updated) <= 300*time.Millisecond {
		return false
	}
	return c.previous.Buttons != 0 || c.previous.Forward != 0 || c.previous.Side != 0 || c.previous.Up != 0
}

func (c *Client) run(ctx context.Context) error {
	defer func() { _ = c.conn.Close() }()
	c.start = time.Now()
	c.nextMove = c.start
	c.firstMoveFrame = -1
	c.lastMoveFrame = -1
	c.handshakeAt = c.start
	_ = c.oob("getchallenge\n")
	buffer := make([]byte, 65535)
	for {
		if ctx.Err() != nil || c.campaignWon || c.stopOnReconnect || c.duration > 0 && time.Since(c.start) >= c.duration || c.stopFile != "" && exists(c.stopFile) {
			if c.connected {
				_ = c.command("disconnect")
			}
			return nil
		}
		_ = c.conn.SetReadDeadline(time.Now().Add(20 * time.Millisecond))
		n, _, e := c.conn.ReadFromUDP(buffer)
		if e == nil {
			c.handle(buffer[:n])
		} else if ne, ok := e.(net.Error); !ok || !ne.Timeout() {
			return e
		}
		if err := c.captureCheckpointRequest(); err != nil {
			if checkpoint.ControlSharingError(err) {
				_ = c.send(nil, false)
				continue
			}
			return err
		}
		if c.checkpointRestoreErr != nil {
			return c.checkpointRestoreErr
		}
		if c.demoErr != nil {
			return c.demoErr
		}
		if held, err := c.holdCombatCheckpoint(); err != nil {
			return err
		} else if held {
			_ = c.send(nil, false)
			continue
		}
		now := time.Now()
		if c.testPairStopFrame > 0 && c.latestFrame < c.testPairStopFrame {
			_ = c.send(nil, false) // Acknowledge reliable stop while awaiting its final frame.
			continue
		}
		if c.testPairStopFrame > 0 && c.latestFrame >= c.testPairStopFrame {
			if c.latestFrame != c.testPairStopFrame {
				return fmt.Errorf("paired stop observation overshot native boundary")
			}
			if err := c.writePairedFinalObservation(now); err != nil {
				return err
			}
			log.Printf("paired_stop_observed frame=%d health=%d", c.latestFrame, c.planner.World.Snapshot.Health)
			_ = c.command("disconnect")
			return nil
		}
		if c.begun && c.strategist != nil {
			if decision, ok := c.strategist.poll(c.planner.World); ok {
				c.planner.applyDecision(decision)
			}
			c.strategist.tick(c.planner.World)
		}
		if c.begun && c.tactician != nil {
			if decision, ok := c.tactician.poll(c.planner.World); ok {
				c.planner.applyTactic(decision)
			}
			c.tactician.tick(c.planner.World)
		}
		handshakeRetry := 2 * time.Second
		if c.testSynchronous {
			// A pooled startup can delay an otherwise reliable signon response.
			// Repeating new/configstrings every 2s accumulates whole replies in
			// the native reliable buffer before a busy instance drains them.
			handshakeRetry = 20 * time.Second
		}
		if c.connected && !c.begun && c.lastHandshake != "" && now.Sub(c.handshakeAt) >= handshakeRetry {
			_ = c.command(c.lastHandshake)
		}
		if c.beginPending != "" && !now.Before(c.beginAt) {
			c.begun = true
			_ = c.command(c.beginPending)
			c.beginPending = ""
		}
		if c.begun && c.checkpointRestore != nil && !c.checkpointRestored {
			_ = c.send(nil, false)
			continue
		}
		if c.testChangeSent && c.mapChanges == 0 && now.Sub(c.testChangeAt) > 10*time.Second {
			c.testChangeTimedOut = true
			log.Printf("scenario map transition timed out from=%s to=%s", c.lastObservedMap, c.testChangeMap)
			return nil
		}
		if err := c.prepareSessionPhase(); err != nil {
			return err
		}
		if err := c.sessionBarrier(now); err != nil {
			return err
		}
		if c.session != nil {
			c.session.Poll(now.Sub(c.start))
			if c.session.Status.State == "failed" {
				return fmt.Errorf("session: %s", c.session.Status.Reason)
			}
		}
		pause, ready, err := c.sessionTransitionBarrier()
		if err != nil {
			return err
		}
		if ready {
			if c.sessionDefinition.Phases[c.sessionPhase+1].Entry == "reconnect" {
				if err := c.releaseSessionReconnect(); err != nil {
					return err
				}
				if err := c.reconnect(); err != nil {
					return err
				}
				c.sessionPendingMap = ""
				continue
			}
			entry := c.planner.World.Map
			if c.sessionDefinition.Phases[c.sessionPhase+1].Entry == "gamemap" {
				if err := c.oob(fmt.Sprintf("rcon %s gamemap %s\n", c.testRconPassword, c.sessionPendingMap)); err != nil {
					return err
				}
				c.sessionPendingMap = ""
				continue
			}
			if explicit := c.sessionDefinition.Phases[c.sessionPhase+1].Scenario.MapEntry; explicit != "" {
				entry = explicit
			}
			mapArg, err := transitionMapArgument(c.sessionPendingMap, entry)
			if err != nil {
				return err
			}
			if err := c.oob(fmt.Sprintf("rcon %s sv_test_map_entry %s\n", c.testRconPassword, mapArg)); err != nil {
				return err
			}
			c.sessionPendingMap = ""
			continue
		}
		if pause {
			continue
		}
		if c.begun && c.testTeleportMap != "" && !c.testTeleportSent && c.planner.World.Map == c.testTeleportMap && c.frameReady {
			p := c.testTeleportPosition
			if err := c.command(fmt.Sprintf("teleport %g %g %g", p[0], p[1], p[2])); err != nil {
				return err
			}
			c.testTeleportSent = true
			if c.testInvulnerable {
				if err := c.command("god"); err != nil {
					return err
				}
			}
			if c.testInitialHealth > 0 {
				if err := c.command(fmt.Sprintf("give health %d", c.testInitialHealth)); err != nil {
					return err
				}
			}
			if c.testWeaponSwitchFixture != "" {
				setup := []string{"give Shotgun", "give Shells 1"}
				if c.testWeaponSwitchFixture == "stocked" {
					setup = append(setup, "give Machinegun", "give Bullets 20")
				}
				setup = append(setup, "use Shotgun")
				if c.testWeaponSwitchFixture == "economy_weak" {
					setup = []string{"give Chaingun", "give Bullets 100", "use Chaingun"}
				} else if c.testWeaponSwitchFixture == "economy_armed" {
					setup = []string{"give Shotgun", "give Shells 20", "use Blaster"}
				} else if c.testWeaponSwitchFixture == "parasite_stocked" || c.testWeaponSwitchFixture == "parasite_blaster" || c.testWeaponSwitchFixture == "parasite_hyper" || c.testWeaponSwitchFixture == "parasite_rail" || c.testWeaponSwitchFixture == "parasite_scarce" {
					setup = []string{"give Shotgun", "give Shells 20"}
					if c.testWeaponSwitchFixture == "parasite_stocked" {
						setup = append(setup, "give Machinegun", "give Bullets 60")
					} else if c.testWeaponSwitchFixture == "parasite_scarce" {
						setup = append(setup, "give Machinegun", "give Bullets 5", "give HyperBlaster", "give Cells 8")
					} else if c.testWeaponSwitchFixture == "parasite_hyper" {
						setup = append(setup, "give HyperBlaster", "give Cells 100")
					} else if c.testWeaponSwitchFixture == "parasite_rail" {
						setup = append(setup, "give Railgun", "give Slugs 10")
					}
					setup = append(setup, "use Shotgun")
				} else if strings.HasPrefix(c.testWeaponSwitchFixture, "economy_pair_") {
					setup = []string{"give HyperBlaster", "give Cells 100", "give Railgun", "give Slugs 10", "give Shotgun", "give Shells 20", "use Blaster"}
				} else if c.testWeaponSwitchFixture == "projectile_blaster" {
					setup = []string{"use Blaster"}
				} else if c.testWeaponSwitchFixture == "projectile_hyper" {
					setup = []string{"give HyperBlaster", "give Cells 100", "use HyperBlaster"}
				} else if c.testWeaponSwitchFixture == "hand_grenade_auto" {
					setup = []string{"give Grenades 5", "use Blaster"}
				} else if c.testWeaponSwitchFixture == "hand_grenade_guard" || handGrenadeArmFixture(c.testWeaponSwitchFixture) || c.testWeaponSwitchFixture == "hand_grenade_observe" {
					setup = []string{"give Grenades 5", "use Grenades"}
				} else if strings.HasPrefix(c.testWeaponSwitchFixture, "rail_") {
					setup = []string{"give Railgun", "give Slugs 10", "use Railgun"}
				}
				var payload []byte
				if c.testSynchronous || c.testHitscanGuardProbe {
					setup = []string{"give Shotgun", "give Shells 20", "use Blaster"}
					if c.testWeaponSwitchFixture == "parasite_machinegun" {
						setup = []string{"give Machinegun", "give Bullets 100", "use Machinegun"}
					} else if multiWeaponFixture(c.testWeaponSwitchFixture) {
						bullets, shells := multiWeaponStock(c.testWeaponSwitchFixture)
						setup = []string{"give Machinegun", fmt.Sprintf("give Bullets %d", bullets), "give Shotgun", fmt.Sprintf("give Shells %d", shells), "use Machinegun"}
						if c.testWeaponSwitchFixture == "parasite_weapons-ssg" {
							setup = []string{"give Machinegun", fmt.Sprintf("give Bullets %d", bullets), "give Shotgun", "give Super Shotgun", fmt.Sprintf("give Shells %d", shells), "use Super Shotgun"}
						} else if c.testWeaponSwitchFixture == "parasite_weapons-grenades-recovery" {
							setup = []string{"give Machinegun", fmt.Sprintf("give Bullets %d", bullets), "give Shotgun", fmt.Sprintf("give Shells %d", shells), "give Grenades 5", "use Grenades"}
						}
					} else if c.testWeaponSwitchFixture == "parasite_shotgun" {
						setup = []string{"give Shotgun", "give Shells 20", "use Shotgun"}
					}
				}
				if c.testInitialInventory != nil {
					command, err := initialInventoryCommand(c.testInitialInventory, c.testInitialWeapon)
					if err != nil {
						return err
					}
					setup = []string{command}
				}
				for _, command := range setup {
					payload = append(payload, 4)
					payload = append(payload, command...)
					payload = append(payload, 0)
				}
				if err := c.send(payload, true); err != nil {
					return err
				}
			}
			c.testTeleportSentFrame = c.latestFrame
			log.Printf("scenario test teleport map=%s target=%v", c.testTeleportMap, p)
			continue
		}
		if c.begun && c.testTeleportSent && !c.testTeleportAfterSent && c.testTeleportAfterFrames > 0 &&
			c.planner.World.Map == c.testTeleportMap && c.frameReady && c.testScenarioAge(c.latestFrame) >= c.testTeleportAfterFrames {
			p := c.testTeleportAfterPosition
			if err := c.command(fmt.Sprintf("teleport %g %g %g", p[0], p[1], p[2])); err != nil {
				return err
			}
			c.testTeleportAfterSent = true
			c.testTeleportAfterSentFrame = c.latestFrame
			log.Printf("scenario second test teleport map=%s target=%v", c.testTeleportMap, p)
			// Shared-clock trials must still send and record this frame's usercmd.
			// Waiting for another packet can otherwise skip the teleport frame.
			if c.testScenarioFrameOrigin == 0 {
				continue
			}
		}
		if c.begun && c.testTeleportAfterSent && !c.testTeleportReturnSent && c.testTeleportReturnAfterFrames > 0 &&
			c.planner.World.Map == c.testTeleportMap && c.frameReady && c.latestFrame-c.testTeleportAfterSentFrame >= c.testTeleportReturnAfterFrames {
			p := c.testTeleportReturnPosition
			if err := c.command(fmt.Sprintf("teleport %g %g %g", p[0], p[1], p[2])); err != nil {
				return err
			}
			c.testTeleportReturnSent = true
			log.Printf("scenario return test teleport map=%s target=%v", c.testTeleportMap, p)
			continue
		}
		if c.begun && c.testSpawnMap != "" && !c.testSpawnSent && c.planner.World.Map == c.testSpawnMap && c.frameReady {
			p := c.testSpawnPosition
			if err := c.command(fmt.Sprintf("spawnentity %s %g %g %g", c.testSpawnClass, p[0], p[1], p[2])); err != nil {
				return err
			}
			c.testSpawnSent = true
			log.Printf("scenario test soldier spawn map=%s target=%v", c.testSpawnMap, p)
			continue
		}
		if c.begun && c.testLineCross && c.firstMoveFrame >= 0 && c.frameReady {
			relativeFrame := c.latestFrame - c.firstMoveFrame
			if relativeFrame >= 3 && !c.testLineEntered {
				if err := c.command("teleport 66 -234 24"); err != nil {
					return err
				}
				c.testLineEntered = true
			} else if relativeFrame >= 5 && !c.testLineLeft {
				if err := c.command("teleport 128 -320 24"); err != nil {
					return err
				}
				c.testLineLeft = true
			}
		}
		if c.begun && c.framePaced && c.testChangeMap != "" && !c.testChangeSent &&
			c.firstMoveFrame >= 0 && c.lastMoveFrame-c.firstMoveFrame >= c.testChangeAfter &&
			c.latestFrame > c.lastMoveFrame {
			entry := c.lastObservedMap
			if c.testChangeEntry != "" {
				entry = c.testChangeEntry
			}
			mapArg, err := transitionMapArgument(c.testChangeMap, entry)
			if err != nil {
				return err
			}
			if err := c.oob(fmt.Sprintf("rcon %s sv_test_map_entry %s\n", c.testRconPassword, mapArg)); err != nil {
				return err
			}
			c.testChangeSent = true
			c.testChangeAt = now
			log.Printf("scenario map change requested from=%s to=%s entry=%s after=%d frames", c.lastObservedMap, c.testChangeMap, c.lastObservedMap, c.testChangeAfter)
			continue
		}
		if c.framePaced && c.gameFrames > 0 && c.firstMoveFrame >= 0 &&
			c.budgetFrames() >= c.gameFrames && c.latestFrame > c.lastMoveFrame {
			if c.connected {
				_ = c.command("disconnect")
			}
			return nil
		}
		if c.framePaced && c.frameReady && c.scenarioResultPath != "" && c.scenario == nil && c.session == nil {
			stop, err := c.scenarioShouldStop()
			if err != nil {
				return err
			}
			if stop {
				log.Printf("scenario_stop_frame=%d scenario_terminal_frame=%d", c.lastMoveFrame, c.scenarioCompletion.EndFrame)
				if c.connected {
					_ = c.command("disconnect")
				}
				return nil
			}
		}
		if c.begun && (!c.framePaced && now.After(c.nextMove) || c.framePaced && c.frameReady && c.latestFrame > c.lastMoveFrame || c.needsSafetyStop(now)) {
			frame := c.latestFrame
			safetyStop := c.needsSafetyStop(now)
			if c.testGroundEdgeProbe && c.testTeleportSent {
				c.planner.setTestGroundEdgeGoal()
			}
			if c.testDoorProbe && c.testTeleportSent {
				c.planner.setTestDoorGoal()
			}
			if c.testDoorPassProbe && c.testTeleportSent {
				s := c.planner.World.Snapshot
				if s.Map == "base2" && s.OnGround && math.Abs(s.Self[0]-c.testTeleportPosition[0]) < 8 && math.Abs(s.Self[1]+800) < 8 {
					c.testDoorPassStarted = true
				}
				if c.testDoorPassStarted {
					c.planner.setTestDoorPassGoal()
				}
			}
			if c.testButtonProbe && c.testTeleportSent {
				c.planner.setTestButtonGoal()
			}
			combatObservation := c.combatObservation(now)
			var combatAdvice *CombatAdvice
			if c.testCombatAdvice && c.testCombatGo && !safetyStop && !c.idle {
				a := c.planner.reactiveCombatAdvice(combatObservation, c.previous, now, c.combatAdviceHistory)
				combatAdvice = &a
			}
			cmd, proposedCombatCommand, combatSelection, directCombat := c.combatCommand(combatObservation, now)
			chatMessage := ""
			holdPosition := c.testHoldPosition || c.shouldHoldOnMap()
			if !directCombat && !c.idle && !safetyStop && !holdPosition && !c.planner.testSetupHold && now.Sub(c.planner.World.Updated) <= 300*time.Millisecond {
				chatMessage = c.planChat.command(c.planner, now)
				if chatMessage != "" {
					if err := c.command(chatMessage); err != nil {
						return err
					}
				}
			}
			if c.testCombatBarrier && !c.testCombatGo && c.testTeleportSent {
				s := c.planner.World.Snapshot
				weaponReady := !c.testProjectileComparison || projectileFixtureWeaponReady(c.testWeaponSwitchFixture, s.Weapon)
				if c.testSynchronous {
					weaponReady = synchronousFixtureWeaponReady(c.testWeaponSwitchFixture, s) && s.Health == int16(c.testInitialHealth) && math.Abs(s.Self[2]-c.testTeleportPosition[2]) < 1
					if c.testInitialInventory != nil {
						weaponReady = initialInventoryReady(c.testInitialInventory, c.testInitialWeapon, s) && s.Health == int16(c.testInitialHealth) && math.Abs(s.Self[2]-c.testTeleportPosition[2]) < 1
					}
				}
				if s.OnGround && s.Health > 0 && math.Abs(s.Self[0]-c.testTeleportPosition[0]) < 1 && math.Abs(s.Self[1]-c.testTeleportPosition[1]) < 1 && weaponReady {
					if err := c.command("test_combat_ready"); err != nil {
						return err
					}
				}
			}
			pairSetup := strings.HasPrefix(c.testWeaponSwitchFixture, "economy_pair_") && !c.testPairReady
			if pairSetup && c.testTeleportSent && c.testScenarioAge(c.latestFrame) >= 10 {
				if !c.testPairBlasterRequested {
					if err := c.command("use Blaster"); err != nil {
						return err
					}
					c.testPairBlasterRequested = true
				} else if c.planner.World.Snapshot.Weapon == "Blaster" && c.planner.World.Snapshot.InventoryKnown && c.planner.World.Snapshot.InventoryAgeFrames <= 1 {
					c.testPairReady = true
					pairSetup = false
				}
			}
			weaponRequest := ""
			// An idle paired walker still needs observed equipment for the
			// synchronous reset barrier. This does not enable combat decisions.
			observeInventory := !c.idle || c.testSynchronous && c.testCombatBarrier || c.scenario != nil && c.scenario.Scenario.ActorInventory
			if !safetyStop && observeInventory && (!c.planner.testSetupHold || c.testWalkThenPlan) && now.Sub(c.planner.World.Updated) <= 300*time.Millisecond {
				if !directCombat && !c.planner.testSetupHold && !c.idle && !pairSetup && !c.testProjectileComparison && (!multiWeaponFixture(c.testWeaponSwitchFixture) || c.combatControl.mode == "rules" && c.testCombatGo) && c.shotgunFixtureAllowsRulesWeaponChoice() && c.testWeaponSwitchFixture != "parasite_machinegun" && !(c.testWeaponSwitchFixture == "hand_grenade_observe" || handGrenadeArmFixture(c.testWeaponSwitchFixture) && !c.testHandGrenadeArmDone) {
					if !c.planner.grenadeThrowPending(c.planner.World.Snapshot) && !c.planner.grenadeSelectionPending(c.planner.World.Snapshot) {
						buttonWeapon := c.planner.button != nil && c.planner.button.action == "shoot"
						if buttonWeapon {
							if c.planner.World.Snapshot.Weapon != "Blaster" && c.planner.World.Snapshot.Frame%10 == 0 {
								weaponRequest = "use Blaster"
							}
						} else {
							weaponRequest = c.planner.grenadeWeaponRequest(c.planner.World.Snapshot, cmd)
						}
						if weaponRequest == "" && !buttonWeapon {
							weaponRequest = c.weaponSwitch.command(c.planner.World.Snapshot)
						}
					}
				}
				if request := c.inventoryWatch.command(c.planner.World.Snapshot); request != "" {
					if err := c.command(request); err != nil {
						return err
					}
				}
				if directCombat && combatSelection.Candidate.Weapon != "" {
					weaponRequest = "use " + combatSelection.Candidate.Weapon
				}
				if c.combatControl.campaignEvaluation {
					var holdFire bool
					weaponRequest, holdFire = c.planner.bunk1SupershotgunRequest(c.planner.World.Snapshot, weaponRequest)
					if holdFire {
						cmd.Buttons &^= 1
						c.planner.World.Command.LimitReason = "bunk1_supershotgun_reserve"
					}
					if directCombat {
						weaponRequest, holdFire = boss2PreserveSlugsRequest(c.planner.World.Snapshot, weaponRequest)
						if holdFire {
							cmd.Buttons &^= 1
							c.planner.World.Command.LimitReason = "boss2_preserve_slugs_for_makron"
						}
					}
				}
				if d := c.planner.World.Campaign; d != nil && (d.State == "disable_jail1_turbine" || d.State == "open_jail1_ladder_hatch" ||
					d.State == securityGridGoalState || d.State == mine3FuseGoalState) &&
					!campaignConfirmedThreat(c.planner.World.Snapshot) {
					weaponRequest = ""
					if s := c.planner.World.Snapshot; s.Weapon != "Blaster" && s.Frame%10 == 0 {
						weaponRequest = "use Blaster"
					}
				}
				// Equipment is a frozen reset condition until native release. A
				// rules weapon preference must not prevent a Blaster fixture from
				// becoming ready when its primary enemy is Soldier or Infantry.
				if c.testSynchronous && !c.testCombatGo && c.testWeaponSwitchFixture == "parasite_blaster" {
					weaponRequest = ""
					if c.planner.World.Snapshot.Weapon != "Blaster" {
						weaponRequest = "use Blaster"
					}
				}
				if weaponRequest != "" {
					if err := c.command(weaponRequest); err != nil {
						return err
					}
					if strings.HasPrefix(weaponRequest, "use ") && c.combatControl.last.Frame == c.planner.World.Snapshot.Frame {
						c.combatControl.weaponRequests.record(c.combatControl.last, strings.TrimPrefix(weaponRequest, "use "))
					}
				}
			}
			if pairSetup {
				cmd = quake.UserCmd{Msec: 50}
				c.planner.World.Command = CommandDecision{MoveSource: "none", AimSource: "none", LimitReason: "test_weapon_setup"}
			}
			if c.testProjectileComparison && !projectileFixtureWeaponReady(c.testWeaponSwitchFixture, c.planner.World.Snapshot.Weapon) {
				cmd.Buttons &^= 1
				c.planner.World.Command.LimitReason = "test_weapon_setup"
			}
			if (c.testGroundEdgeProbe || c.testDoorProbe || c.testDoorPassProbe || c.testButtonProbe) && c.testTeleportSent && !c.planner.World.Snapshot.OnGround {
				cmd = quake.UserCmd{}
				c.planner.World.Command = CommandDecision{MoveSource: "none", AimSource: "none", LimitReason: "test_teleport_settling"}
			}
			if holdPosition {
				cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
				c.planner.World.Command.MoveSource = "test_hold"
			}
			if c.planner.testSetupHold {
				cmd = quake.UserCmd{}
				c.planner.World.Command = CommandDecision{MoveSource: "none", AimSource: "none", LimitReason: "test_setup_hold"}
			}
			if c.idle {
				cmd = quake.UserCmd{}
				c.planner.World.Command = CommandDecision{MoveSource: "none", AimSource: "none", LimitReason: "test_idle"}
			}
			if c.testCombatBarrier && !c.testCombatGo {
				cmd.Forward, cmd.Side, cmd.Up, cmd.Buttons = 0, 0, 0, 0
				c.planner.World.Command.LimitReason = "test_combat_barrier"
			}
			if c.testCombatBarrier && !c.testSynchronous && c.testCombatGo && c.latestFrame-c.testCombatGoFrame < 10 {
				cmd.Buttons &^= 1
				c.planner.World.Command.LimitReason = "test_combat_observe"
			}
			if handGrenadeArmFixture(c.testWeaponSwitchFixture) && !safetyStop && !c.planner.testSetupHold && !c.idle {
				cmd = c.testArmHandGrenade(cmd)
			}
			if c.testWeaponSwitchFixture == "hand_grenade_observe" && !safetyStop && !c.idle {
				s := c.planner.World.Snapshot
				cmd.Pitch, cmd.Yaw, cmd.Roll = -s.DeltaAngles[0], -s.DeltaAngles[1], -s.DeltaAngles[2]
				cmd.Buttons &^= 1
				c.planner.World.Command.AimSource = "test_grenade_observe_pose"
			}
			var observerKill, observerRespawn bool
			if !safetyStop && c.sessionDefinition != nil && c.session == nil {
				fault := c.sessionDefinition.Phases[c.sessionPhase].ObserverRespawn
				var err error
				observerKill, observerRespawn, err = c.sessionObserverCycle.tick(fault, c.sessionStartFrame, frame, c.planner.World.Snapshot.Health)
				if err != nil {
					return err
				}
				if observerKill {
					if err := c.command("kill"); err != nil {
						return err
					}
				}
				if observerRespawn {
					cmd.Buttons = 1
					c.planner.World.Command.LimitReason = "test_observer_respawn"
				}
			}
			if c.sessionDefinition != nil && c.sessionDefinition.ReadinessBarrier && (c.sessionStartFrame == 0 || frame < c.sessionStartFrame) {
				cmd = quake.UserCmd{}
				c.planner.World.Command = CommandDecision{MoveSource: "none", AimSource: "none", LimitReason: "session_barrier"}
			}
			jumpAge := c.latestFrame - c.testTeleportAfterSentFrame
			if (c.scenario != nil || c.session != nil) && !safetyStop {
				s := c.planner.World.Snapshot
				in := harness.Input{Frame: frame, Generation: c.spawncount, Map: s.Map, Self: s.Self, OnGround: s.OnGround, Health: s.Health, PhaseStart: c.sessionStartFrame, Connection: c.connection}
				var d harness.Decision
				var status *harness.Status
				if c.session != nil {
					signal, err := c.sessionStepSignal()
					if err != nil {
						return err
					}
					in.StepSignal = signal
					decision := c.session.Tick(in, now.Sub(c.start))
					d, c.sessionPendingMap = decision.Decision, decision.ChangeMap
					status = &c.session.Status.Phase
				} else {
					d = c.scenario.Tick(in)
					status = &c.scenario.Status
				}
				cmd = quake.UserCmd{}
				if d.NewStep {
					c.scenarioPath = testWalkPath{}
				}
				if status.State == "running" {
					status.MovementReason = ""
				}
				if d.Place != nil {
					v := *d.Place
					if err := c.command(fmt.Sprintf("teleport %g %g %g", v[0], v[1], v[2])); err != nil {
						return err
					}
				}
				if d.Kill {
					if err := c.command("kill"); err != nil {
						return err
					}
				}
				if d.Respawn {
					cmd.Buttons = 1
				}
				if d.Push != nil {
					// Scripted actor input: real server collision/touch handlers
					// resolve the contact, independently of the bot's path guard.
					cmd = worldMove(cmd, s, d.Push[0]-s.Self[0], d.Push[1]-s.Self[1], 100, false)
					status.MovementReason = "scripted_push"
				}
				if d.ShootTeammate {
					cmd = scenarioShootTeammate(s, c.planner.World.Geometry)
					status.MovementReason = "scripted_shoot_teammate"
				}
				if d.Walk != nil {
					cmd, status.MovementReason = testWalkDiagnostic(s, *d.Walk, c.planner.World.Geometry, c.planner.Nav)
					if d.Route {
						cmd = c.scenarioPath.command(s, *d.Walk, c.planner.World.Geometry, c.planner.Nav)
						status.MovementReason = c.scenarioPath.reason
						if d.NewStep {
							if c.session != nil {
								c.session.RejectRoute(c.scenarioPath.reason)
							} else {
								c.scenario.RejectRoute(c.scenarioPath.reason)
							}
						}
					}
				}
				c.planner.World.Command = CommandDecision{MoveSource: "test_scenario", AimSource: "none", LimitReason: status.State}
			}
			if !safetyStop && c.testTeleportSent && c.planner.World.Map == c.testTeleportMap && c.testWalkFrames > 0 {
				age := c.testWalkAge(frame)
				if age >= c.testWalkAfterFrames && age < c.testWalkAfterFrames+c.testWalkFrames {
					cmd = testWalkCommand(c.planner.World.Snapshot, c.testWalkTarget, c.planner.World.Geometry, c.planner.Nav)
					if c.testRunInSpeed > 0 {
						cmd = testRunInCommand(c.planner.World.Snapshot, c.testWalkTarget, float64(c.testRunInSpeed), c.planner.World.Geometry, c.planner.Nav)
					}
					if c.testWalkRoute {
						cmd = c.testWalkPath.command(c.planner.World.Snapshot, c.testWalkTarget, c.planner.World.Geometry, c.planner.Nav)
					}
					c.planner.World.Command = CommandDecision{MoveSource: "test_walk", AimSource: "test_walk"}
					if c.testWalkRoute {
						c.planner.World.Command.LimitReason = c.testWalkPath.reason
					}
					if c.testWalkRunIn {
						c.planner.World.Command.MoveSource = "test_movement_run_in"
						if c.testCombatBarrier {
							c.planner.World.Command.MoveSource = "test_combat_run_in"
						}
					}
				}
			}
			if c.testTeleportAfterSent && (c.testJumpAfterTeleportFrames > 0 &&
				jumpAge >= c.testJumpAfterTeleportFrames && jumpAge < c.testJumpAfterTeleportFrames+4 ||
				c.testJumpAgainAfterTeleportFrames > 0 && jumpAge >= c.testJumpAgainAfterTeleportFrames &&
					jumpAge < c.testJumpAgainAfterTeleportFrames+4) {
				cmd.Up = 400
				c.planner.World.Command.MoveSource = "test_jump"
			}
			if c.testTeacherVertical && c.testCombatGo && !safetyStop {
				if exercise, active := teacherVerticalCommand(cmd, c.latestFrame-c.testCombatGoFrame); active {
					cmd = exercise
					c.planner.World.Command = CommandDecision{MoveSource: "teacher_vertical_primitive", AimSource: "teacher_hold", LimitReason: "teacher_vertical_primitive"}
				}
			}
			if c.framePaced {
				jump := c.planner.jump
				moveSource := c.planner.World.Command.MoveSource
				shortJumpStep := jump != nil && (moveSource == "gap_jump" || jump.factoryCrossing != "" && moveSource == jump.factoryCrossing) &&
					(jump.phase == 2 && jump.motionMsec != 0 || jump.phase == 1 && jump.preciseTakeoff)
				shortPlatformStep := moveSource == "fact2_first_machine_platform" || moveSource == "fact2_seventh_bridge_runup" ||
					moveSource == "fact1_return_platform_position"
				if safetyStop || !shortJumpStep && !shortPlatformStep {
					cmd.Msec = 100
				}
				if safetyStop {
					log.Printf("safety stop: no fresh observation for %s after frame=%d", now.Sub(c.planner.World.Updated).Truncate(time.Millisecond), frame)
				} else if c.firstMoveFrame < 0 {
					c.firstMoveFrame = frame
					c.firstMoveAt = now
				} else if frame > c.lastMoveFrame+1 {
					c.frameGaps += frame - c.lastMoveFrame - 1
				}
			}
			if !directCombat && c.framePaced && !safetyStop && !c.idle && c.planner.elevator == nil && c.planner.button == nil && c.planner.jump == nil {
				if braked, ok := brakeGroundCoast(c.planner.World.Snapshot, cmd, c.planner.World.Geometry); ok {
					input := cmd
					c.planner.World.Command.BrakeInput = &input
					cmd = braked
					c.planner.World.Command.MoveSource = "ground_coast_brake"
				} else if braked, ok := brakeClosingDoorApproach(c.planner.doorPrevious, c.planner.World.Snapshot, cmd, c.planner.World.Geometry); ok {
					input := cmd
					c.planner.World.Command.BrakeInput = &input
					cmd = braked
					c.planner.World.Command.MoveSource = "door_approach_brake"
					c.planner.World.Command.MoveLimitReason = "dynamic_door_closing"
				} else if c.planner.World.Command.MoveLimitReason == "dynamic_door_blocked" {
					if braked, ok := brakeClosingDoorCoast(c.planner.doorPrevious, c.planner.World.Snapshot, cmd, c.planner.World.Geometry); ok {
						input := cmd
						c.planner.World.Command.BrakeInput = &input
						cmd = braked
						c.planner.World.Command.MoveSource = "door_coast_brake"
					}
				}
			}
			if !safetyStop && !holdPosition && !c.idle && c.combatControl.campaignEvaluation {
				cmd = c.recoverBase2ShuttleWall(cmd)
				if c.travelRecovery && c.planner.Campaign && !directCombat {
					cmd = c.recoverTravel(cmd)
				}
			}
			if !safetyStop && !holdPosition && !c.idle && c.combatControl.campaignEvaluation &&
				os.Getenv("Q2_BASE3_EXIT_FACING") == "1" {
				if facing, ok := c.planner.faceBase3Exit(cmd); ok {
					cmd = facing
					c.planner.World.Command.AimSource = "campaign_exit_facing"
				}
			}
			if !safetyStop && !holdPosition && !c.idle && c.combatControl.campaignEvaluation &&
				os.Getenv("Q2_BASE2_AVOID_RETURN_BUTTON") == "1" {
				if move, ok := c.planner.avoidBase2ReturnButton(cmd); ok {
					cmd = move
					c.planner.World.Command.MoveSource = "campaign_avoid_return_button"
				}
			}
			if !safetyStop && !holdPosition && !c.idle && c.combatControl.campaignEvaluation {
				snapshot := c.planner.World.Snapshot
				if move, ok := c.planner.avoidBase2ShuttleBacktrack(snapshot, cmd); ok {
					cmd = move
					c.planner.World.Command.MoveSource = "base2_shuttle_backtrack_guard"
				}
				fighting := bunk1CombatFirstFighting(snapshot)
				fallingBack := c.combatPressure.fallBack(snapshot, c.combatControl.life, fighting)
				deferObjective := fighting && os.Getenv("Q2_BUNK1_DEFER_OBJECTIVE_IN_COMBAT") == "1"
				if move, ok := c.planner.ware1LeaveCargoTrain(snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.ware1CargoGate(snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.ware1EntryRampRejoin(snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.ware1FuseRampFoot(snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.ware1TrackNorthLip(snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.bunk1ForcefieldEgress(snapshot, cmd, fighting); ok {
					cmd = move
				} else if move, ok := c.planner.bunk1WallCrateBypass(snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.bunk1WallLipDrop(snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.bunk1WallShelfRejoin(snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.bunk1NorthRouteRejoin(snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.bunk1NorthRampRejoin(snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.bunk1SpawnShelfStep(snapshot, cmd); ok {
					cmd = move
				} else if directCombat {
					if move, ok := c.planner.bunk1NorthRampKite(snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.bunk1NorthCorridorRetreat(snapshot, cmd, fallingBack); ok {
						cmd = move
					} else if move, ok := c.planner.bunk1WallLowerMeleeRetreat(snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.bunk1WestMeleeRetreat(snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.bunk1UnderGalleryAdvance(snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.bunk1BridgeDropAndFire(snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.bunk1BridgeUpperApproachAndFire(snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.bunk1ForcefieldGapCombatMove(snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.bunk1BridgeCombatMove(snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.bunk1WestCrateBypass(snapshot, cmd, true); ok {
						cmd = move
					} else if move, ok := c.planner.bunk1ForcefieldCombatApproach(snapshot, cmd, fallingBack, deferObjective); ok {
						cmd = move
					} else if move, ok := c.planner.bunk1SpawnLiftCombatMove(cmd); ok {
						cmd = move
					} else if move, ok := c.planner.bunk1MainLiftCombatApproach(cmd, fighting && !fallingBack, fallingBack); ok {
						cmd = move
						if fallingBack && c.planner.World.Command.MoveLimitReason == "" {
							c.planner.World.Command.MoveLimitReason = "bunk1_combat_pressure"
						}
					}
				}
				if waiting := c.planner.bunk1ButtonEffectWait(snapshot); waiting != "" {
					cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
					c.planner.World.Command.MoveSource = waiting
				} else if !deferObjective {
					if shot, ok := c.planner.bunk1ForcefieldCombatShot(snapshot, c.previous, cmd); ok {
						cmd = shot
					} else if !directCombat || !fighting || fallingBack {
						if move, ok := c.planner.campaignDependencyButtonCommand(cmd); ok {
							cmd = move
							c.planner.World.Command.MoveSource = "campaign_dependency_button"
						}
					}
				}
			}
			if c.combatControl.campaignEvaluation {
				if !safetyStop && !holdPosition && !c.idle {
					if directCombat {
						if move, ok := c.planner.base1DrainWalkDown(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
					}
					cmd = c.planner.leaveJail2ReturnLift(c.planner.World.Snapshot, cmd)
					cmd = c.planner.ware1ClearWestButtonCorner(c.planner.World.Snapshot, cmd)
					cmd = c.planner.ware1TrackEdgeBrake(c.planner.World.Snapshot, cmd)
					if move, ok := c.planner.ware1LeaveLoweredHatch(c.planner.World.Snapshot, cmd); ok {
						cmd = move
					}
					if directCombat {
						if move, ok := c.planner.ware1CallLiftCorridor(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.ware1FloorDoorCombatMove(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.ware1VentGrill(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.ware1StorageLowerLift(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.ware1StorageCargoHoist(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.ware2GapMove(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.ware2ExitStairsMove(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.ware2ConsoleCombatMove(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.ware2SouthRampMove(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.ware2NorthStairsMove(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.ware2DetentionLiftMove(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.securityUpperCorridorCombatMove(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.mintroSouthCorridorMove(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.mine2TouchMachinerySwitch(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.mine2RejoinFromLift(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.mine2LiftMove(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.mine3BridgeSlopeMove(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.factoryExitButtonMove(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.jail1StepOverEntryDoor(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						cmd = c.planner.avoidBase2ReturnLift(c.planner.World.Snapshot, cmd)
						cmd = c.planner.base2ShuttleCombatStep(c.planner.World.Snapshot, cmd)
						cmd = c.planner.base3KeyRouteCombatStep(c.planner.World.Snapshot, cmd)
						cmd = c.planner.base3KeyParasiteRetreat(c.planner.World.Snapshot, cmd)
						cmd = c.planner.base3KeyLedgeBrake(c.planner.World.Snapshot, cmd)
						if move, ok := c.planner.rejoinBase3UnderStairs(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.rejoinBase3ExitLedge(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.base3KeyLedgeRejoin(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						cmd = c.planner.base3SouthDeckDescentCommand(c.planner.World.Snapshot, cmd)
						cmd = c.planner.bunk1CrateLaneBrake(c.planner.World.Snapshot, cmd)
						if move, ok := c.planner.bunk1PitShelfDescent(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1MainLiftLowerApproach(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1RejoinCrateLane(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1CrateWalkDown(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1NorthLiftCombatDescent(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1WarehouseLiftMove(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						cmd = c.planner.bunk1WarehouseLandingBrake(c.planner.World.Snapshot, cmd)
						cmd = c.planner.bunk1LavaBankBrake(c.planner.World.Snapshot, cmd)
						cmd = c.planner.bunk1PoolTakeoffBrake(c.planner.World.Snapshot, cmd)
						if move, ok := c.planner.bunk1LeaveCrateLift(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1DescentCommand(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1LeaveDescentGallery(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1LavaBridgeCommand(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1LeaveEastBridgeDeck(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1RejoinPoolHall(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1PoolApproachLedgeJump(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1PoolApproachRampRejoin(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1PoolJumpCombatCommand(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1PoolLandingEgress(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1PoolButtonCombatCommand(cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1PoolRimEntry(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1PoolSwimCommand(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1PoolNorthShelfJump(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1PoolShelfRejoin(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1PoolStepCommand(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1PoolLiftCommand(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.bunk1PoolLiftLandingCombatMove(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
					}
					if move, ok := c.planner.holdBase2LiftAscent(c.planner.World.Snapshot, cmd); ok {
						cmd = move
						c.planner.World.Command.MoveSource = "campaign_lift_ascent"
					} else if move, ok := c.planner.leaveBase2Lift(cmd); ok {
						cmd = move
						c.planner.World.Command.MoveSource = "campaign_lift_landing"
					} else if move, ok := c.planner.clearBase2LiftRim(c.planner.World.Snapshot, cmd); ok {
						cmd = move
						c.planner.World.Command.MoveSource = "campaign_lift_clear_rim"
					}
					if directCombat {
						if move, ok := c.planner.boss2LeaveArenaLift(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.boss1HangarCombatMove(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.city1RejoinStreet(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.city1LeaveTrapLedge(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
					}
					if move, ok := c.planner.bunk1PoolBreathe(c.planner.World.Snapshot, cmd); ok {
						cmd = move
					}
					if move, ok := c.planner.boss2CoverMove(c.planner.World.Snapshot, cmd); ok {
						cmd = move
					}
					var riderTransition bool
					cmd, riderTransition = c.planner.boss2RiderTransition(c.planner.World.Snapshot, cmd)
					if move, ok := c.planner.boss2DodgeBFG(c.planner.World.Snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.boss2DodgeAttackWindup(c.planner.World.Snapshot, cmd); ok {
						cmd = move
					} else if !riderTransition {
						if move, ok := c.planner.boss2MakronSpacing(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						} else if !strings.HasPrefix(c.planner.World.Command.MoveSource, "boss2_cover_") {
							if move, ok := c.planner.boss2HealthCornerExit(c.planner.World.Snapshot, cmd); ok {
								cmd = move
							} else if move, ok := c.planner.boss2WestArenaCornerExit(c.planner.World.Snapshot, cmd); ok {
								cmd = move
							} else if move, ok := c.planner.boss2RejoinArena(c.planner.World.Snapshot, cmd, true); ok {
								cmd = move
							}
						}
					}
					if directCombat && ware1CubeTrial(c.planner.World.Snapshot) {
						if move, ok := c.planner.ware1TrackDropApproach(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.ware1TrackDropCombat(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
						if move, ok := c.planner.ware1TrackUnderpass(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.ware1TrackLadder(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.ware1LeaveTrackLadder(c.planner.World.Snapshot, cmd, true); ok {
							cmd = move
						}
						if move, ok := c.planner.combatGrenadeEvade(cmd, nil, true); ok {
							cmd = move
						} else {
							cmd = c.planner.ware1GrenadeBrake(cmd)
						}
						if move, ok := c.planner.ware1TrackJumpWithAim(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						} else if move, ok := c.planner.ware1StoragePitRimDrop(c.planner.World.Snapshot, quake.UserCmd{Yaw: cmd.Yaw, Msec: cmd.Msec}); ok {
							cmd = move
						} else if move, ok := c.planner.ware1ClimbRouteLadder(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						} else if move, ok := c.planner.ware1StairDescent(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
					}
				}
			}
			// Late traversal controllers also replace movement. In particular
			// the turbine swimmer must not overwrite a checkpoint hold.
			if c.combatControl.campaignEvaluation && !safetyStop && !holdPosition && !c.idle {
				if move, ok := c.planner.base2LeaveWestJumpLedge(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				cmd = c.planner.bunk1UpperGalleryBrake(c.planner.World.Snapshot, cmd, directCombat)
				cmd = c.planner.bunk1PoolHealthShelfRejoin(c.planner.World.Snapshot, cmd)
				cmd = c.planner.guardBunk1ExplosiveShot(c.planner.World.Snapshot, cmd)
				cmd = c.planner.guardBunk1DelayedBarrelShot(c.planner.World.Snapshot, cmd)
				cmd = c.planner.guardBunk1WarehouseReturn(c.planner.World.Snapshot, cmd)
				if move, ok := c.planner.ware2ConveyorBankMove(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				cmd = c.planner.guardJail3ReturnExit(c.planner.World.Snapshot, cmd)
				if move, ok := c.planner.jail3KeyTreadCorner(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				} else if directCombat {
					cmd = c.planner.jail3KeyTreadCombatStep(c.planner.World.Snapshot, cmd)
				}
				if directCombat {
					cmd = c.planner.guardJail3RedKeyShelf(c.planner.World.Snapshot, cmd)
				}
				cmd = c.planner.guardJail5ReturnExit(c.planner.World.Snapshot, cmd)
				cmd = c.planner.guardMine1ReturnExit(c.planner.World.Snapshot, cmd)
				cmd = c.planner.guardMine3ReturnExit(c.planner.World.Snapshot, cmd)
				cmd = c.planner.guardPower2ReturnExit(c.planner.World.Snapshot, cmd)
				cmd = c.planner.guardPower2CoolingCliff(c.planner.World.Snapshot, cmd)
				if directCombat {
					if move, ok := c.planner.power2CoolingStairMove(c.planner.World.Snapshot, cmd, true); ok {
						cmd = move
					}
				}
				if move, ok := c.planner.power2CoolingApproachCorner(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.power2RejoinCoolingRoute(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.power2CoolingGalleryMove(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.power2CoolingExitRamp(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.cool1PumpMove(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				cmd = c.planner.power1RedKeyContact(c.planner.World.Snapshot, cmd)
				if move, ok := c.planner.power1RedKeyGateApproach(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.power1RejoinRedKeyRoute(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.power1ReactorLiftExit(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.power1ExitGalleryMove(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				cmd = c.planner.brakePower1ReactorShaft(cmd)
				if move, ok := c.planner.bunk1LeaveDisconnectedRamp(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.jail1CanalSwim(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if directCombat {
					cmd = c.planner.hangarBridgeDuringCombat(c.planner.World.Snapshot, cmd)
				}
				if move, ok := c.planner.labFreightMove(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if c.travelRecovery {
					if move, ok := c.planner.climbObservedCampaignLadder(c.planner.World.Snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.descendObservedCampaignLadder(c.planner.World.Snapshot, cmd); ok {
						cmd = move
					}
				}
				if directCombat && ware1CubeTrial(c.planner.World.Snapshot) {
					cmd = c.planner.ware1ShaftCombatMove(cmd)
				}
				if move, ok := c.planner.fact1CrossLavaBridge(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.fact1LeaveDrainValve(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.fact1ApproachDrainValve(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.fact1GalleryRampWalk(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.fact1ClimbGalleryLadder(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.fact1PipeShelfRejoin(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.fact1PipeWaterJump(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.fact1PipeBreathe(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if directCombat {
					if move, ok := c.planner.fact2RideEntryLift(c.planner.World.Snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.fact2LeaveFirstMachine(c.planner.World.Snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.fact2CrossConveyor(c.planner.World.Snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.fact1ReturnWalkway(c.planner.World.Snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.fact1CrossUpperLaserDeck(c.planner.World.Snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.fact1CrossExitVat(c.planner.World.Snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.fact1LowerGalleryRejoin(c.planner.World.Snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.fact1GalleryPlatformRide(c.planner.World.Snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.fact1GalleryWestBridge(c.planner.World.Snapshot, cmd); ok {
						cmd = move
					} else if move, ok := c.planner.fact1GalleryCatwalk(c.planner.World.Snapshot, cmd); ok {
						cmd = move
					} else if c.planner.World.Command.Skill != "walk_off" {
						if move, ok := c.planner.fact1GalleryShelfDrop(c.planner.World.Snapshot, cmd); ok {
							cmd = move
						}
					}
				}
				if shot, ok := c.planner.jail1ObstacleShot(c.planner.World.Snapshot, cmd); ok {
					cmd = shot
				}
				if move, ok := c.planner.jail1TurbineSwim(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.jail1StartRejoin(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.jail1LowerCorridorRejoin(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.jail1ExitMove(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.jail2EscapeHallRecess(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.jail2RedReturnCorner(c.planner.World.Snapshot, cmd); ok {
					cmd = move
					c.planner.World.Command.MoveLimitReason = ""
				} else if move, ok := c.planner.jail2BlueKeyRamp(c.planner.World.Snapshot, cmd, true); ok {
					cmd = move
				}
				if move, ok := c.planner.jail2TouchBlueGateTrigger(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.jail2CrossOpeningBlueGate(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.jail2StepOverWestDoor(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.securityReacquireSupertank(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.securityDescendHatchLadder(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.securityGridCommand(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.mine3LowerEntranceMove(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.mine3BridgeWaterExit(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.mine3BridgeLadder(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.mine3BridgeReturnDrop(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.mine3BridgeSwim(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.mine3FactoryLiftApproach(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				} else if move, ok := c.planner.mine3TouchFactoryButton(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.mine3DrillMove(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				if move, ok := c.planner.mine4RailApproach(c.planner.World.Snapshot, cmd); ok {
					cmd = move
				}
				cmd = c.planner.jail5EntryDoorStep(c.planner.World.Snapshot, cmd)
			}
			snapshot := c.planner.World.Snapshot
			const pmFreeze, buttonAny = 4, 128
			if !safetyStop && !holdPosition && !c.idle && c.combatControl.campaignEvaluation &&
				c.planner.Campaign && snapshot.PMStateKnown && snapshot.PMType == pmFreeze &&
				snapshot.Map == c.planner.campaignMap && c.planner.campaignTransition != "" {
				// End-of-unit intermissions wait for BUTTON_ANY. The engine
				// ignores it until the scoreboard's minimum duration expires.
				cmd = quake.UserCmd{Msec: cmd.Msec, Buttons: buttonAny}
				c.planner.World.Command = CommandDecision{MoveSource: "campaign_intermission", AimSource: "none"}
			}
			if cmd.Buttons&1 != 0 {
				c.attacks++
			}
			clientSequence := c.seq
			light, lightKnown := c.planner.World.Geometry.StaticLightLevel(c.planner.World.Snapshot.EyePoint(), c.decoder.Config, c.latestFrame)
			cmd.Light = light
			lightSource := "bsp_static"
			if !lightKnown {
				lightSource = "unavailable"
			}
			if c.testLight != nil {
				cmd.Light = byte(*c.testLight)
				lightSource = "test_override"
			}
			if !safetyStop && !holdPosition && !c.idle {
				if move, ok := c.planner.fact1ExitCorridorGrenadeEvade(cmd); ok {
					cmd = move
				}
				cmd = c.planner.ware1AvoidPrematureReturn(c.planner.World.Snapshot, cmd)
				cmd = c.planner.guardUnfinishedReturn(c.planner.World.Snapshot, cmd)
				cmd = c.planner.ware2CloseParasiteRetreat(c.planner.World.Snapshot, cmd)
				cmd = c.planner.guardWare2ReturnExit(c.planner.World.Snapshot, cmd)
				cmd = c.planner.guardJail1Alarm(c.planner.World.Snapshot, cmd)
				cmd = c.planner.guardMineApproachLava(c.planner.World.Snapshot, cmd)
				if c.travelRecovery {
					cmd = c.planner.holdCampaignLift(c.planner.World.Snapshot, cmd)
					cmd = c.planner.guardJail5RockEdge(c.planner.World.Snapshot, cmd)
					cmd = c.planner.city1StreetCrossing(c.planner.World.Snapshot, cmd)
					cmd = c.planner.campaignBreathe(c.planner.World.Snapshot, cmd)
				}
			}
			if err := c.send(quake.MovePacket(cmd, c.previous, clientSequence), false); err != nil {
				return err
			}
			var stall *CampaignStall
			if c.planner.Campaign && c.combatControl.campaignEvaluation && c.framePaced {
				if safetyStop || holdPosition || c.idle {
					c.travelProgress.reset()
					c.visitCoverage = CampaignCoverage{}
					c.travelWall = campaignWallRecovery{}
				} else {
					stall = c.observeTravel(cmd)
				}
			}
			if c.traceFile != nil && c.framePaced {
				var combat *policy.Capture
				if c.combatCapture {
					s := c.planner.World.Snapshot
					o := combatObservation
					proposed := proposedCombatCommand
					combat = &policy.Capture{Provider: "rules", Observation: o,
						ClientSequence:  clientSequence,
						Selection:       combatSelection,
						CommandAtUnixNS: now.UnixNano(),
						Proposed:        policy.FromCommand(o, proposed, s.DeltaAngles, ""), Applied: policy.FromCommand(o, cmd, s.DeltaAngles, weaponRequest),
						ProposedCommand: proposed, AppliedCommand: cmd, Changed: policy.ControlChanged(proposed, cmd),
						LimitReason: c.planner.World.Command.LimitReason, MoveLimitReason: c.planner.World.Command.MoveLimitReason,
						LabelQuality: "unreviewed_teacher; tactical guards already embedded; final guards and client overrides recorded"}
					if c.testTeacherVertical && combat.LimitReason == "teacher_vertical_primitive" {
						combat.TeacherPrimitive = "vertical_flat_v1"
						combat.LabelQuality = "scripted primitive; not tactical movement or positive combat quality"
					}
					if !directCombat {
						combat.TeacherAimSource = c.planner.World.Command.AimSource
						combat.TeacherAimEntity = c.planner.World.Command.AimEntity
					}
					if directCombat {
						combat.Provider = combatSelection.ProviderVersion
						combat.Proposed = *combatSelection.Candidate
						combat.LabelQuality = "diagnostic_probe; not learned weights or positive demonstration"
						if strings.HasPrefix(combat.Provider, "bc_mlp:") {
							combat.LabelQuality = "trained BC candidate; unaccepted gameplay; not positive teacher demonstration"
						}
						if strings.HasPrefix(combat.Provider, "ppo:") {
							combat.LabelQuality = "PPO policy candidate; not teacher demonstration or accepted combat"
						}
					}
				}
				entry := struct {
					CombatAdvice       *CombatAdvice           `json:"combat_advice,omitempty"`
					Combat             *policy.Capture         `json:"combat_policy,omitempty"`
					CampaignControl    *campaignControl        `json:"campaign_control,omitempty"`
					LightSource        string                  `json:"light_source"`
					Connection         int                     `json:"connection"`
					ObserverKill       bool                    `json:"test_observer_kill,omitempty"`
					ObserverRespawn    bool                    `json:"test_observer_respawn,omitempty"`
					SessionStartFrame  int                     `json:"session_start_frame,omitempty"`
					Session            *harness.SessionStatus  `json:"session,omitempty"`
					Map                string                  `json:"map"`
					Spawncount         int                     `json:"spawncount"`
					EpisodeFrame       int                     `json:"episode_frame"`
					Frame              int                     `json:"frame"`
					ObservationFrame   int                     `json:"observation_frame"`
					ObservationAgeMS   int64                   `json:"observation_age_ms"`
					RelativeFrame      int                     `json:"relative_frame"`
					ClientSequence     uint32                  `json:"client_sequence"`
					Self               quake.Vec3              `json:"self"`
					SelfEntity         int                     `json:"self_entity"`
					Teammate           *quake.Vec3             `json:"teammate,omitempty"`
					TeammateEntity     int                     `json:"teammate_entity,omitempty"`
					LastTeammate       *quake.Vec3             `json:"last_teammate,omitempty"`
					TeammateAgeFrames  *int                    `json:"teammate_age_frames,omitempty"`
					Health             int16                   `json:"health"`
					Ammo               int16                   `json:"ammo"`
					Armor              int16                   `json:"armor"`
					Weapon             string                  `json:"weapon"`
					WeaponRequest      string                  `json:"weapon_request,omitempty"`
					WeaponReason       string                  `json:"weapon_reason,omitempty"`
					Inventory          []quake.InventoryItem   `json:"inventory,omitempty"`
					InventoryKnown     bool                    `json:"inventory_known"`
					InventoryAgeFrames int                     `json:"inventory_age_frames"`
					OnGround           bool                    `json:"on_ground"`
					PMType             byte                    `json:"pm_type"`
					PMTime             byte                    `json:"pm_time"`
					PMFlags            byte                    `json:"pm_flags"`
					PMStateKnown       bool                    `json:"pm_state_known"`
					CheckedWallSlide   bool                    `json:"checked_wall_slide"`
					CollisionBodies    []quake.Object          `json:"collision_bodies,omitempty"`
					CompactSolids      bool                    `json:"compact_solids,omitempty"`
					SelfVelocity       quake.Vec3              `json:"self_velocity"`
					Gravity            int16                   `json:"gravity"`
					GunFrame           int                     `json:"gun_frame"`
					GrenadePrediction  *GrenadePrediction      `json:"grenade_prediction,omitempty"`
					Explosions         []quake.ExplosionEvent  `json:"explosions,omitempty"`
					Projectiles        []quake.Object          `json:"projectiles,omitempty"`
					Barrels            []quake.Object          `json:"barrels,omitempty"`
					ViewAngles         [3]int16                `json:"view_angles"`
					KickAngles         quake.Vec3              `json:"kick_angles_degrees"`
					KickAnglesKnown    bool                    `json:"kick_angles_known"`
					GroundPrediction   *GroundPrediction       `json:"ground_prediction,omitempty"`
					PmovePrediction    *PmoveGroundPrediction  `json:"pmove_ground_prediction,omitempty"`
					GroundSurface      string                  `json:"ground_surface"`
					GroundDynamicModel int                     `json:"ground_dynamic_model,omitempty"`
					Ducked             bool                    `json:"ducked"`
					DeltaAngles        [3]int16                `json:"delta_angles"`
					Goal               string                  `json:"goal"`
					ChatMessage        string                  `json:"chat_message,omitempty"`
					Campaign           *CampaignDecision       `json:"campaign,omitempty"`
					Stall              *CampaignStall          `json:"campaign_stall,omitempty"`
					Tactic             *TacticalDecision       `json:"tactic,omitempty"`
					GoalPoint          *quake.Vec3             `json:"goal_point,omitempty"`
					Route              []quake.Waypoint        `json:"route,omitempty"`
					Jump               *JumpTrace              `json:"jump_plan,omitempty"`
					Pickups            []quake.Object          `json:"pickups,omitempty"`
					Obstacles          []quake.Object          `json:"obstacles,omitempty"`
					Defeated           []quake.Object          `json:"defeated,omitempty"`
					Pickup             *PickupAttempt          `json:"pickup,omitempty"`
					ResourceYield      *ResourceYield          `json:"resource_yield,omitempty"`
					ResourceRisk       *ResourceRisk           `json:"resource_risk,omitempty"`
					Resources          []ResourceMemory        `json:"resource_memory,omitempty"`
					TestHealthMasked   bool                    `json:"test_health_masked,omitempty"`
					Scenario           *harness.Status         `json:"scenario,omitempty"`
					SearchTarget       *quake.Vec3             `json:"search_target,omitempty"`
					SearchAttempt      *SearchAttempt          `json:"search_attempt,omitempty"`
					SearchRoute        *SearchRouteCheck       `json:"search_route,omitempty"`
					TeammateSound      *TeammateSoundCue       `json:"teammate_sound,omitempty"`
					TeammateMotion     *TeammateMotion         `json:"teammate_motion,omitempty"`
					TeammateEvidence   *TeammateEvidence       `json:"teammate_evidence,omitempty"`
					Navigation         string                  `json:"navigation"`
					GeometryStatus     string                  `json:"geometry_status"`
					Elevator           string                  `json:"elevator,omitempty"`
					Movers             []quake.Mover           `json:"movers,omitempty"`
					Beams              []quake.BeamObservation `json:"beams,omitempty"`
					RemovedEntities    []int                   `json:"removed_entities,omitempty"`
					DeltaFrame         int                     `json:"delta_frame,omitempty"`
					Suppressed         byte                    `json:"suppressed,omitempty"`
					LaserEvidence      []LaserEvidence         `json:"laser_evidence,omitempty"`
					Sounds             []quake.SoundEvent      `json:"sounds,omitempty"`
					Enemies            []quake.Object          `json:"enemies,omitempty"`
					Arbitration        CommandDecision         `json:"arbitration"`
					Command            quake.UserCmd           `json:"sent_command"`
				}{
					Connection:   c.connection,
					Combat:       combat,
					CombatAdvice: combatAdvice,
					ObserverKill: observerKill, ObserverRespawn: observerRespawn,
					SessionStartFrame: c.sessionStartFrame,
					Session:           c.sessionStatus(),
					Map:               c.planner.World.Map, Spawncount: c.spawncount, EpisodeFrame: c.moves,
					Frame: frame, ObservationFrame: c.planner.World.Snapshot.Frame,
					ObservationAgeMS: now.Sub(c.planner.World.Updated).Milliseconds(),
					RelativeFrame:    frame - c.firstMoveFrame, ClientSequence: clientSequence,
					LightSource: lightSource,
					Self:        c.planner.World.Snapshot.Self, SelfEntity: c.decoder.PlayerNumber, Teammate: c.planner.World.Snapshot.Teammate,
					TeammateEntity:    c.planner.World.Snapshot.TeammateEntity,
					LastTeammate:      c.planner.World.Snapshot.LastTeammate,
					TeammateAgeFrames: c.planner.World.Snapshot.TeammateAgeFrames,
					Health:            c.planner.World.Snapshot.Health, OnGround: c.planner.World.Snapshot.OnGround, Ducked: c.planner.World.Snapshot.Ducked,
					DeltaAngles:  c.planner.World.Snapshot.DeltaAngles,
					SelfVelocity: c.planner.World.Snapshot.SelfVelocity,
					PMType:       c.planner.World.Snapshot.PMType, PMTime: c.planner.World.Snapshot.PMTime,
					PMFlags: c.planner.World.Snapshot.PMFlags, PMStateKnown: c.planner.World.Snapshot.PMStateKnown,
					CollisionBodies:    c.planner.World.Snapshot.CollisionBodies,
					CheckedWallSlide:   c.combatControl.checkedWallSlide,
					GroundPrediction:   diagnoseGroundStep(c.planner.World.Snapshot, cmd, c.planner.World.Geometry),
					PmovePrediction:    predictPmoveGround(c.planner.World.Snapshot, cmd, c.planner.World.Geometry),
					GroundSurface:      c.planner.World.Geometry.GroundFrictionStatus(c.planner.World.Snapshot.Self),
					GroundDynamicModel: nearbyGroundBrushModel(c.planner.World.Snapshot, c.planner.World.Geometry),
					Ammo:               c.planner.World.Snapshot.Ammo, Armor: c.planner.World.Snapshot.Armor,
					Weapon: c.planner.World.Snapshot.Weapon, WeaponRequest: weaponRequest,
					WeaponReason: c.weaponSwitch.reason,
					Inventory:    c.planner.World.Snapshot.Inventory, InventoryKnown: c.planner.World.Snapshot.InventoryKnown, InventoryAgeFrames: c.planner.World.Snapshot.InventoryAgeFrames,
					Goal: c.planner.World.Goal, ChatMessage: chatMessage, SearchTarget: c.planner.World.SearchTarget,
					Campaign: c.planner.World.Campaign,
					Stall:    stall,
					Tactic:   c.planner.World.Tactic,
					Route:    c.planner.World.Route, Jump: c.planner.World.Jump, Gravity: c.planner.World.Snapshot.Gravity, GunFrame: c.planner.World.Snapshot.GunFrame, ViewAngles: c.planner.World.Snapshot.ViewAngles, Pickups: c.planner.World.Snapshot.Pickups,
					KickAngles: c.planner.World.Snapshot.KickAngles, KickAnglesKnown: c.planner.World.Snapshot.KickAnglesKnown,
					Beams:            c.planner.World.Snapshot.Beams,
					RemovedEntities:  c.planner.World.Snapshot.RemovedEntities,
					DeltaFrame:       c.planner.World.Snapshot.DeltaFrame,
					Suppressed:       c.planner.World.Snapshot.Suppressed,
					LaserEvidence:    c.planner.World.LaserEvidence,
					Pickup:           c.planner.World.Pickup,
					Obstacles:        c.planner.World.Snapshot.Obstacles,
					Barrels:          c.planner.World.Snapshot.Barrels,
					Defeated:         c.planner.World.Snapshot.Defeated,
					ResourceYield:    c.planner.World.ResourceYield,
					ResourceRisk:     c.planner.World.ResourceRisk,
					Resources:        c.planner.resourceMemory(),
					TestHealthMasked: c.testHealthMasked(c.planner.World.Snapshot),
					Scenario:         c.scenarioStatus(),
					SearchAttempt:    c.planner.World.SearchAttempt,
					SearchRoute:      c.planner.World.SearchRoute,
					TeammateSound:    c.planner.World.TeammateSound,
					TeammateMotion:   c.planner.World.TeammateMotion,
					TeammateEvidence: c.planner.World.TeammateEvidence,
					Navigation:       c.planner.World.Navigation,
					GeometryStatus:   c.planner.World.GeometryStatus,
					Elevator:         c.planner.World.Elevator, Movers: c.planner.World.Snapshot.Movers,
					Sounds:            c.planner.World.Snapshot.Sounds,
					Enemies:           c.planner.World.Snapshot.Enemies,
					Arbitration:       c.planner.World.Command,
					GrenadePrediction: c.planner.World.GrenadePrediction,
					Projectiles:       c.planner.World.Snapshot.Projectiles,
					Explosions:        c.planner.World.Snapshot.Explosions,
					Command:           cmd,
				}
				if c.planner.hasGoal {
					goal := c.planner.goalPoint
					entry.GoalPoint = &goal
				}
				if j := c.campaignJournal; j != nil {
					control := compactControl(combat, len(entry.Route))
					entry.Combat, entry.CampaignControl = j.eventControl(combat, control)
					if err := j.observe(entry.Spawncount, entry.Health, stall, &entry); err != nil {
						return err
					}
					// Never present a shortened observation as a training sample.
					entry.CampaignControl = control
					entry.Combat = nil
					entry.Route = entry.Route[:min(len(entry.Route), 3)]
					entry.Resources = nil
					entry.Obstacles = nil
					entry.Pickups = nil
					entry.CollisionBodies = compactCollisionBodies(entry.CollisionBodies)
					entry.CompactSolids = true
				}
				data, err := json.Marshal(entry)
				if err != nil {
					return err
				}
				if _, err = c.traceFile.Write(append(data, '\n')); err != nil {
					return err
				}
			}
			if c.testCombatAdvice {
				c.combatAdviceHistory.observe(combatObservation, cmd)
			}
			c.previous = cmd
			c.moves++
			if c.framePaced && !safetyStop {
				if c.combatControl.campaignEvaluation {
					c.campaignClock.record(c.spawncount, frame)
				}
				c.lastMoveFrame = frame
				if err := c.publishScenarioCompletion(); err != nil {
					return err
				}
			} else {
				c.nextMove = c.nextMove.Add(50 * time.Millisecond)
				if c.nextMove.Before(now.Add(-250 * time.Millisecond)) {
					c.nextMove = now.Add(50 * time.Millisecond)
				}
			}
		}
		if c.frames > 0 && c.frames%100 == 0 && now.Sub(c.lastFrame) < 100*time.Millisecond && c.moves%100 == 0 {
			w := c.planner.World
			log.Printf("map=%s frame=%d self=%v teammate=%v goal=%s nav=%s route=%d enemies=%d", w.Map, w.Snapshot.Frame, w.Snapshot.Self, w.Snapshot.Teammate, w.Goal, w.Navigation, len(w.Route), len(w.Snapshot.Enemies))
		}
	}
}
func exists(path string) bool { _, e := os.Stat(path); return e == nil }
