package main

import "github.com/wowsims/classic/sim/core/proto"

func init() {
	specs["rogue_assassination"] = &specSetup{
		uiDir: "ui/rogue",
		raid:  rogueLevel60Raid,
		// Mutilate takes the Goblin Land Mine since 2026-12-07 (+6.5 on the report request, paired
		// 10k, fairness-20261125-2).
		consumes: func() *proto.Consumes {
			return rogueLevel60Consumes()
		},
		professions: [2]proto.Profession{proto.Profession_Engineering, proto.Profession_Leatherworking},
		withSpec:    rogueWithSpec,
	}
}
