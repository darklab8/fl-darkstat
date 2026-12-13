/*
Tool to parse freelancer configs
*/
package configs_mapped

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"sync"

	"github.com/darklab8/fl-darkstat/configs/configs_mapped/flsr/flsr_missions"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/flsr/flsr_recipes"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/const_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/equipment_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/fx_mapped/fuse_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/initialworld"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/interface_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/missions_mapped/empathy_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/missions_mapped/faction_props_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/missions_mapped/lootprops_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/missions_mapped/mbases_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/missions_mapped/npc_ships"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/missions_mapped/shipclasses_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/rnd_msns_mapped/diff2money"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/rnd_msns_mapped/npcranktodiff"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/ship_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/solar_mapped/loadouts_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/solar_mapped/solararch_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/solar_mapped/stararch_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/universe_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/universe_mapped/systems_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/exe_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/infocard_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/infocard_mapped/infocard"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/parserutils/filefind"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/parserutils/filefind/file"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/parserutils/iniload"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/parserutils/semantic"
	"github.com/darklab8/fl-darkstat/configs/configs_settings"
	"github.com/darklab8/fl-darkstat/configs/configs_settings/logus"
	"github.com/darklab8/fl-darkstat/configs/overrides"
	"github.com/darklab8/fl-darkstat/darkcore/settings/traces"
	"github.com/darklab8/fl-data-discovery/autopatcher"

	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/equipment_mapped/equip_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/equipment_mapped/market_mapped"
	"github.com/darklab8/fl-darkstat/configs/configs_mapped/freelancer_mapped/data_mapped/equipment_mapped/weaponmoddb"
	"github.com/darklab8/fl-darkstat/configs/discovery/base_recipe_items"
	"github.com/darklab8/fl-darkstat/configs/discovery/base_recipe_modules"
	"github.com/darklab8/fl-darkstat/configs/discovery/bases"
	"github.com/darklab8/fl-darkstat/configs/discovery/discoprices"
	"github.com/darklab8/fl-darkstat/configs/discovery/minecontrol"
	"github.com/darklab8/fl-darkstat/configs/discovery/minecontrol_nodes"
	"github.com/darklab8/fl-darkstat/configs/discovery/playercntl_rephacks"
	"github.com/darklab8/fl-darkstat/configs/discovery/pob_goods"
	"github.com/darklab8/fl-darkstat/configs/discovery/techcompat"

	"github.com/darklab8/go-utils/utils"
	"github.com/darklab8/go-utils/utils/timeit"
	"github.com/darklab8/go-utils/utils/utils_logus"
	"github.com/darklab8/go-utils/utils/utils_types"
)

type SiriusRevivalConfig struct {
	FLSRRecipes  *flsr_recipes.Config
	FLSRMissions *flsr_missions.Config
}

type DiscoveryConfig struct {
	Techcompat         *techcompat.Config
	Prices             *discoprices.Config
	BaseRecipeItems    *base_recipe_items.Config
	BaseRecipeModules  *base_recipe_modules.Config
	LatestPatch        autopatcher.Patch
	PlayercntlRephacks *playercntl_rephacks.Config
	PlayerOwnedBases   *pob_goods.Config
	BasesFull          *bases.Config
	Minecontrol        *minecontrol.Config
	MinecontrolNodes   *minecontrol_nodes.Config
}

type MappedConfigs struct {
	filesystem    *filefind.Filesystem
	FreelancerINI *exe_mapped.Config

	Universe *universe_mapped.Config
	Systems  *systems_mapped.Config

	market   *market_mapped.Config
	equip    *equip_mapped.Config
	Goods    *equipment_mapped.Config
	Shiparch *ship_mapped.Config

	InfocardmapINI *interface_mapped.Config
	Infocards      *infocard.Config
	InitialWorld   *initialworld.Config
	Empathy        *empathy_mapped.Config
	MBases         *mbases_mapped.Config
	Consts         *const_mapped.Config
	WeaponMods     *weaponmoddb.Config
	LookProps      *lootprops_mapped.Config

	NpcRankToDiff *npcranktodiff.Config
	DiffToMoney   *diff2money.Config

	FactionProps *faction_props_mapped.Config
	NpcShips     *npc_ships.Config
	ShipClasses  *shipclasses_mapped.Config
	Solararch    *solararch_mapped.Config
	Stararch     *stararch_mapped.Config
	Loadouts     *loadouts_mapped.Config
	Fuses        *fuse_mapped.Config

	Discovery *DiscoveryConfig
	FLSR      *SiriusRevivalConfig

	Overrides overrides.Overrides
}

// Market() is RAM hungry, so we are going to deallocate it when it is no longer necessary in Clean()
// decision is made by using memory profiler, command in taskfile
func (m *MappedConfigs) Market() *market_mapped.Config {
	if m.market == nil {
		logus.Log.Panic("you already deallocated mapped.equip as no longer necessary stuff")
	}
	return m.market
}

// Equip() is RAM hungry, so we are going to deallocate it when it is no longer necessary in Clean()
// decision is made by using memory profiler, command in taskfile
func (m *MappedConfigs) Equip() *equip_mapped.Config {
	if m.equip == nil {
		logus.Log.Panic("you already deallocated mapped.equip as no longer necessary stuff")
	}
	return m.equip
}

func (m *MappedConfigs) Clean() {
	return // Disabled.not updated to functionioning e.GetPoBs/e.GetPoBsToBases.
	// Deallocate not often used stuff here.
	// We deallocate stuff needed only one time during Export() operation pretty much.
	// Technically more clean solution would be passing around those parsed configs... but it requires too much variable passing around.
	// one may be it will be done :)
	m.equip.Files = nil
	// Commodities    []*Commodity
	// CommoditiesMap map[string]*Commodity
	m.equip.Guns = nil
	m.equip.GunMap = nil
	m.equip.Munitions = nil
	m.equip.MunitionMap = nil
	m.equip.Explosions = nil
	m.equip.ExplosionMap = nil
	m.equip.MineDroppers = nil
	m.equip.Mines = nil
	m.equip.MinesMap = nil
	// m.equip.Items = nil
	// m.equip.ItemsMap = nil
	m.equip.ShieldGens = nil
	m.equip.ShidGenMap = nil
	m.equip.Thrusters = nil
	m.equip.ThrusterMap = nil
	m.equip.Engines = nil
	m.equip.EnginesMap = nil
	m.equip.Powers = nil
	m.equip.PowersMap = nil
	m.equip.CounterMeasureDroppers = nil
	m.equip.CounterMeasure = nil
	m.equip.CounterMeasureMap = nil
	m.equip.Scanners = nil
	m.equip.Tractors = nil
	m.equip.Cloaks = nil

	m.market = nil
	m.Systems.SystemsMap = nil
	m.Systems.Systems = nil
	m.Systems.BasesByBases = nil
	m.Systems.BasesByNick = nil
	m.filesystem = nil
	m.FreelancerINI = nil
	m.InfocardmapINI = nil
	m.Empathy = nil
	m.MBases = nil
	m.Consts = nil
	m.WeaponMods = nil
	m.Loadouts = nil
	m.Solararch = nil
	m.NpcShips = nil
	m.FactionProps = nil
	m.DiffToMoney = nil
	m.InitialWorld = nil

	m.Goods.Commodities = nil
	m.Goods.CommoditiesMap = nil
	m.Goods.Files = nil
	m.Goods.Goods = nil
	m.Goods.GoodsMap = nil
	m.Goods.Ships = nil
	m.Goods.ShipsMap = nil
	m.Goods.ShipsMapByHull = nil
	m.Goods.ShipHulls = nil
	m.Goods.ShipHullsMapByShip = nil
}

func NewMappedConfigs() *MappedConfigs {
	return &MappedConfigs{}
}

func (configs *MappedConfigs) GetAvgTradeLaneSpeed() int {
	average_trade_lane_speed := 2250
	if configs.FLSR != nil {
		// make this value part of config files some day
		average_trade_lane_speed = 5000
	}
	return average_trade_lane_speed
}

func getConfigs(filesystem *filefind.Filesystem, paths []*semantic.Path) []*iniload.IniLoader {
	return utils.CompL(paths, func(x *semantic.Path) *iniload.IniLoader {
		return iniload.NewLoader32(filesystem.GetFile(utils_types.FilePath(x.FileName())))
	})
}

func getConfigs2(filesystem *filefind.Filesystem, paths []*semantic.Path) []*iniload.IniLoader {
	return utils.CompL(paths, func(x *semantic.Path) *iniload.IniLoader {
		return iniload.NewLoader32(filesystem.GetFile2(utils_types.FilePath(x.Get())))
	})
}

const (
	DiscoLauncherConfigName = "launcherconfig.xml"
	FlsrLauncherConfigName  = "flsr-launcher.ini"
	DiscoAPI                = "https://disco-api.dd84ai.com" //"https://discoverygc.com"
)

const (
	PobDataUrl = DiscoAPI + "/forums/base_admin.php?action=getjson"
)

func (cfg *MappedConfigs) ReadDiscovery(ctx context.Context, filesystem *filefind.Filesystem) {
	var file_techcompat *iniload.IniLoader
	var file_prices *iniload.IniLoader
	var file_base_recipe_items *iniload.IniLoader
	var file_base_recipe_modules *iniload.IniLoader
	var file_playercntl_rephacks *iniload.IniLoader
	var file_minecontrol *iniload.IniLoader
	var file_minecontrol_nodes *iniload.IniLoader

	var all_files []*iniload.IniLoader

	var Discovery *DiscoveryConfig
	if techcom := filesystem.GetFile(DiscoLauncherConfigName); techcom != nil {
		Discovery = &DiscoveryConfig{}
		file_techcompat = iniload.NewLoader64(file.NewWebFile(DiscoAPI + "/gameconfigpublic/techcompat.cfg"))
		file_prices = iniload.NewLoader64(file.NewWebFile(DiscoAPI + "/gameconfigpublic/prices.cfg"))
		file_base_recipe_items = iniload.NewLoader64(file.NewWebFile(DiscoAPI + "/gameconfigpublic/base_recipe_items.cfg"))
		file_base_recipe_modules = iniload.NewLoader64(file.NewWebFile(DiscoAPI + "/gameconfigpublic/base_recipe_modules.cfg"))
		file_playercntl_rephacks = iniload.NewLoader64(file.NewWebFile(DiscoAPI + "/gameconfigpublic/playercntl_rephacks.cfg"))
		file_minecontrol = iniload.NewLoader64(file.NewWebFile(DiscoAPI + "/gameconfigpublic/minecontrol.cfg"))
		file_minecontrol_nodes = iniload.NewLoader64(file.NewWebFile(DiscoAPI + "/gameconfigpublic/minecontrol_nodes.cfg"))
		all_files = append(
			all_files,
			file_techcompat,
			file_prices,
			file_base_recipe_items,
			file_base_recipe_modules,
			file_playercntl_rephacks,
			file_minecontrol,
			file_minecontrol_nodes,
		)

		if latest_patch_file := filesystem.GetFile(autopatcher.AutopatherFilename); latest_patch_file != nil {
			logus.LogCli.Infoln("latest_patch_file=", latest_patch_file)
			latest_patch_file_fp := latest_patch_file.GetFilepath()
			patch_data, err := os.ReadFile(latest_patch_file_fp.ToString())
			if !logus.Log.CheckError(err, "failed to unmarshal patch") {
				err := json.Unmarshal(patch_data, &Discovery.LatestPatch)
				logus.Log.CheckWarn(err, "failed to unmarshal latest patch")
			}
			logus.LogCli.Infoln("p.Discovery.LatestPatch=", Discovery.LatestPatch)
		}
	}

	timeit.NewTimerF(func() {
		var wg sync.WaitGroup
		wg.Add(len(all_files))
		for _, file := range all_files {
			go func(file *iniload.IniLoader) {
				file.Scan()
				wg.Done()
			}(file)
		}
		wg.Wait()
	}, timeit.WithMsg("Scanned ini loaders"))

	if Discovery != nil {
		var wg sync.WaitGroup
		wg.Go(func() {
			Discovery.Techcompat = techcompat.Read(file_techcompat)
		})
		wg.Go(func() {
			Discovery.Prices = discoprices.Read(file_prices)
		})
		wg.Go(func() {
			Discovery.BaseRecipeItems = base_recipe_items.Read(file_base_recipe_items)
		})
		wg.Go(func() {
			Discovery.BaseRecipeModules = base_recipe_modules.Read(file_base_recipe_modules)
		})
		wg.Go(func() {
			Discovery.PlayercntlRephacks = playercntl_rephacks.Read(file_playercntl_rephacks)
		})
		wg.Go(func() {
			Discovery.Minecontrol = minecontrol.Read(file_minecontrol)
		})
		wg.Go(func() {
			Discovery.MinecontrolNodes = minecontrol_nodes.Read(file_minecontrol_nodes)
		})
		file_public_bases := file.NewWebFile(PobDataUrl)
		var err error
		Discovery.PlayerOwnedBases, err = pob_goods.Read(ctx, file_public_bases)
		logus.Log.CheckPanic(err, "failed to read pobs data on darkstat start")

		if configs_settings.Env.FullBasesAPIURL != "" {
			file_private_bases := file.NewWebFile(configs_settings.Env.FullBasesAPIURL)
			Discovery.BasesFull, err = bases.Read(ctx, file_private_bases)
			logus.Log.CheckPanic(err, "failed to read pobs full on darkstat start")
		}
		wg.Wait()
		cfg.Discovery = Discovery
	}
}

func (m *MappedConfigs) ReadInfocardsWithDiscoOverrides(filesystem *filefind.Filesystem) {
	var infocards_override *file.File
	if m.Discovery != nil {
		infocards_override = file.NewWebFile(DiscoAPI + "/gameconfigpublic/infocard_overrides.cfg")
	}
	m.Infocards, _ = infocard_mapped.Read(filesystem, m.FreelancerINI, infocards_override)
}

func (m *MappedConfigs) Read(ctx context.Context, file1path utils_types.FilePath) *MappedConfigs {
	ctx, span := traces.Tracer.Start(ctx, "MappedConfigs.Read")
	defer span.End()

	logus.Log.Info("Parse START for FreelancerFolderLocation=", utils_logus.FilePath(file1path))
	filesystem := filefind.FindConfigs(file1path)
	m.filesystem = filesystem
	m.FreelancerINI = exe_mapped.Read(iniload.NewLoader32(filesystem.GetFile(exe_mapped.FILENAME_FL_INI)).Scan())

	files_goods := getConfigs(filesystem, m.FreelancerINI.Goods)
	files_fuses := getConfigs2(filesystem, m.FreelancerINI.Fuses)
	files_market := getConfigs(filesystem, m.FreelancerINI.Markets)
	files_equip := getConfigs(filesystem, m.FreelancerINI.Equips)
	files_shiparch := getConfigs(filesystem, m.FreelancerINI.Ships)
	files_loadouts := getConfigs2(filesystem, m.FreelancerINI.Loadouts)
	file_universe := iniload.NewLoader32(filesystem.GetFile(universe_mapped.FILENAME))
	file_interface := iniload.NewLoader32(filesystem.GetFile(interface_mapped.FILENAME_FL_INI))

	// float32 can't parse precisely enough required numbers. it reads precisely only until 16_777_126
	// so you have to use float64 here
	file_initialworld := iniload.NewLoader64(filesystem.GetFile(initialworld.FILENAME))
	file_empathy := iniload.NewLoader32(filesystem.GetFile(empathy_mapped.FILENAME))
	file_mbases := iniload.NewLoader32(filesystem.GetFile(mbases_mapped.FILENAME))
	file_lootprops := iniload.NewLoader32(filesystem.GetFile(lootprops_mapped.FILENAME))

	file_consts := iniload.NewLoader32(filesystem.GetFile(const_mapped.FILENAME))
	file_weaponmoddb := iniload.NewLoader32(filesystem.GetFile(weaponmoddb.FILENAME))

	file_diff2money := iniload.NewLoader32(filesystem.GetFile(diff2money.FILENAME))
	file_npcranktodiff := iniload.NewLoader32(filesystem.GetFile(npcranktodiff.FILENAME))

	file_faction_props := iniload.NewLoader32(filesystem.GetFile(faction_props_mapped.FILENAME))
	file_npc_ships := iniload.NewLoader32(filesystem.GetFile(npc_ships.FILENAME))
	file_solararch := iniload.NewLoader32(filesystem.GetFile(solararch_mapped.FILENAME))
	files_stararch := getConfigs2(filesystem, m.FreelancerINI.Stars)
	file_shipclasses := iniload.NewLoader32(filesystem.GetFile(shipclasses_mapped.FILENAME))
	all_files := append(files_goods, files_market...)
	all_files = append(all_files, files_equip...)
	all_files = append(all_files, files_shiparch...)
	all_files = append(all_files, files_loadouts...)
	all_files = append(all_files, files_fuses...)
	all_files = append(all_files, files_stararch...)
	all_files = append(all_files,
		file_universe,
		file_interface,
		file_initialworld,
		file_empathy,
		file_mbases,
		file_lootprops,
		file_consts,
		file_weaponmoddb,
		file_diff2money,
		file_npcranktodiff,
		file_faction_props,
		file_npc_ships,
		file_solararch,
		file_shipclasses,
	)

	if filesystem.GetFile(FlsrLauncherConfigName) != nil ||
		filesystem.GetFile("flsr-texts.dll") != nil ||
		filesystem.GetFile("flsr-dialogs.dll") != nil {
		m.FLSR = &SiriusRevivalConfig{}
		flsr_recipes_file := filesystem.GetFile(flsr_recipes.FILENAME0)
		if flsr_recipes_file != nil {
			file1 := iniload.NewLoader64(flsr_recipes_file).Scan()
			m.FLSR.FLSRRecipes = flsr_recipes.Read([]*iniload.IniLoader{
				file1,
			})
		} else {
			flsr_recipes_file1 := filesystem.GetFile(flsr_recipes.FILENAME1)
			flsr_recipes_file2 := filesystem.GetFile(flsr_recipes.FILENAME2)
			flsr_recipes_file3 := filesystem.GetFile(flsr_recipes.FILENAME3)
			file1 := iniload.NewLoader64(flsr_recipes_file1).Scan()
			file2 := iniload.NewLoader64(flsr_recipes_file2).Scan()
			file3 := iniload.NewLoader64(flsr_recipes_file3).Scan()
			m.FLSR.FLSRRecipes = flsr_recipes.Read([]*iniload.IniLoader{
				file1,
				file2,
				file3,
			})
		}
	}

	m.ReadDiscovery(ctx, filesystem)

	timeit.NewTimerF(func() {
		var wg sync.WaitGroup
		wg.Add(len(all_files))
		for index, file := range all_files {
			go func(file *iniload.IniLoader) {
				defer func() {
					if r := recover(); r != nil {
						logus.LogCli.Errorln("Recovered in f", r)

						if file == nil {
							logus.LogCli.Errorln("file/iniloader is nil. File does not exist? ", file, index)
						} else {
							if file.File == nil {
								logus.LogCli.Errorln("file.File is nil", file.File, index)
							} else {
								logus.LogCli.Errorln("file.File that causes it", file.File.GetFilepath(), index)
							}
						}
						panic(r)
					}
				}()
				file.Scan()
				wg.Done()
			}(file)
		}
		wg.Wait()
	}, timeit.WithMsg("Scanned ini loaders"))

	overrides_file := filesystem.GetFile(overrides.FILENAME)
	if overrides_file != nil {
		logus.Log.Info("found overrides file")
		m.Overrides = overrides.Read(overrides_file.GetFilepath())
	}

	timeit.NewTimerF(func() {
		var wg sync.WaitGroup

		wg.Go(func() {
			timeit.NewTimerF(func() {
				m.Universe = universe_mapped.Read(file_universe, filesystem)
				m.Systems = systems_mapped.Read(m.Universe, filesystem)
			}, timeit.WithMsg("map systems"))
		})

		if m.FLSR != nil {
			filesystem := filefind.FindConfigs(file1path.Join("EXE", "flhook_plugins", "missions"))
			if len(filesystem.Files) == 0 {
				logus.Log.Panic("expected to find FLSR/flhoook_plugins/missions, but found none :|")
			}

			loaded_files := []*iniload.IniLoader{}
			for _, file := range filesystem.Files {
				if !strings.Contains(file.GetFilepath().ToString(), ".ini") {
					continue
				}
				loaded_files = append(loaded_files, iniload.NewLoader32(file).Scan())
			}
			m.FLSR.FLSRMissions = flsr_missions.Read(loaded_files)
		}

		wg.Go(func() {
			m.market = market_mapped.Read(files_market)
		})
		wg.Go(func() {
			m.equip = equip_mapped.Read(files_equip)
		})
		wg.Go(func() {
			m.Fuses = fuse_mapped.Read(files_fuses)
		})
		wg.Go(func() {
			m.Stararch = stararch_mapped.Read(files_stararch)
		})
		wg.Go(func() {
			m.Goods = equipment_mapped.Read(files_goods)
		})
		wg.Go(func() {
			m.Shiparch = ship_mapped.Read(files_shiparch)
		})
		wg.Go(func() {
			m.InfocardmapINI = interface_mapped.Read(file_interface)
		})
		wg.Go(func() {
			m.ReadInfocardsWithDiscoOverrides(filesystem)
		})
		wg.Go(func() {
			m.InitialWorld = initialworld.Read(file_initialworld)
		})
		wg.Go(func() {
			m.Empathy = empathy_mapped.Read(file_empathy)
		})
		wg.Go(func() {
			m.MBases = mbases_mapped.Read(file_mbases)
		})
		wg.Go(func() {
			m.LookProps = lootprops_mapped.Read(file_lootprops)
		})
		wg.Go(func() {
			m.Consts = const_mapped.Read(file_consts)
		})
		wg.Go(func() {
			m.WeaponMods = weaponmoddb.Read(file_weaponmoddb)
		})
		wg.Go(func() {
			m.NpcRankToDiff = npcranktodiff.Read(file_npcranktodiff)
			m.DiffToMoney = diff2money.Read(file_diff2money)
		})

		wg.Go(func() {
			m.FactionProps = faction_props_mapped.Read(file_faction_props)
			m.NpcShips = npc_ships.Read(file_npc_ships)
		})

		wg.Go(func() {
			m.Solararch = solararch_mapped.Read(file_solararch)
		})

		wg.Go(func() {
			m.Loadouts = loadouts_mapped.Read(files_loadouts)
		})

		wg.Go(func() {
			m.ShipClasses = shipclasses_mapped.Read(file_shipclasses)
		})

		wg.Wait()
	}, timeit.WithMsg("Mapped stuff"))

	logus.Log.Info("Parse OK for FreelancerFolderLocation=", utils_logus.FilePath(file1path))

	return m
}

type IsDruRun bool

func (p *MappedConfigs) Write(is_dry_run IsDruRun) {
	// write
	files := []*file.File{}

	files = append(files, p.Universe.Write())
	files = append(files, p.Systems.Write()...)
	files = append(files, p.market.Write()...)
	files = append(files, p.equip.Write()...)
	files = append(files, p.Goods.Write()...)
	files = append(files, p.Shiparch.Write()...)
	files = append(files, p.InfocardmapINI.Write())
	files = append(files, p.InitialWorld.Write())
	files = append(files, p.Empathy.Write())
	files = append(files, p.MBases.Write())
	files = append(files, p.Consts.Write())
	files = append(files, p.WeaponMods.Write())

	if is_dry_run {
		return
	}

	for _, file := range files {
		file.WriteLines()
	}
}
