package launcher

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/zeithrold/block/internal/gamesession"
)

func (w Workspace) Doctor(ctx context.Context, id, javaName, accountName string) ([]Diagnostic, error) {
	settings, settingsErr := w.readSettings()
	game, versionErr := w.resolveVersion(id)
	report := []Diagnostic{checkResult("Workspace", settingsErr), checkResult("Game version", versionErr)}
	if settingsErr == nil && versionErr == nil {
		report[0] = checkResult("Workspace", w.checkGameDataMode(settings, game.manifest.Block))
		java, javaErr := selectJava(ctx, settings, game.manifest, javaName)
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		report = append(report, checkResult("Java", javaErr))
		var fileCheck Diagnostic
		if javaErr != nil {
			// The Java architecture determines platform-specific files. Only the
			// version's client JAR is required regardless of runtime selection.
			fileCheck = w.checkClientFile(game)
			if fileCheck.State == "OK" {
				fileCheck = Diagnostic{"Game files", "Skipped", "the Java runtime could not be resolved"}
			}
		} else {
			plan, planErr := w.buildPlan(game, settings, java, "")
			if planErr == nil && len(plan.missing) > 0 {
				planErr = fmt.Errorf("%d missing file(s), including %s", len(plan.missing), plan.missing[0])
			}
			fileCheck = checkResult("Game files", planErr)
		}
		report = append(report, fileCheck)
		mods, err := w.CheckMods(ctx, id)
		if len(mods) == 0 {
			report = append(report, checkResult("Mods", err))
		}
		for _, issue := range mods {
			issue.Check = "Mods / " + issue.Check
			report = append(report, issue)
		}
		packs, err := w.ListContent(id, ResourcePacks)
		packCheck := Diagnostic{Check: "Resource packs", State: "OK"}
		if err != nil {
			packCheck.State, packCheck.Reason = "Warning", firstDiagnosticLine(err)
		} else {
			var incompatible int
			for _, entry := range packs.Entries {
				pack := entry.ResourcePack
				if pack.Selected == "Yes" && (pack.Compatibility == "Too old" || pack.Compatibility == "Too new") {
					incompatible++
				}
			}
			if incompatible > 0 {
				packCheck.State, packCheck.Reason = "Warning", fmt.Sprintf("%d selected pack(s) are incompatible", incompatible)
			}
		}
		report = append(report, packCheck)
	} else {
		for _, check := range []string{"Java", "Game files", "Mods", "Resource packs"} {
			report = append(report, Diagnostic{check, "Skipped", "workspace or version could not be resolved"})
		}
	}
	account, err := gamesession.Open(accountName)
	if err == nil && account.UsesAuthlib() && settingsErr == nil {
		_, err = (Plan{workspace: w, settings: settings}).injector()
	}
	report = append(report, checkResult("Account", err))
	return report, ctx.Err()
}

func (w Workspace) checkClientFile(game version) Diagnostic {
	root, err := os.OpenRoot(w.root)
	if err != nil {
		return checkResult("Game files", err)
	}
	defer func() { _ = root.Close() }()
	client := versionFile(game.clientJarID, ".jar")
	var plan Plan
	if err := plan.needFile(root, client); err != nil {
		return checkResult("Game files", err)
	}
	if len(plan.missing) != 0 {
		return Diagnostic{"Game files", "Error", "missing " + client}
	}
	return Diagnostic{Check: "Game files", State: "OK"}
}

func checkResult(check string, err error) Diagnostic {
	if err != nil {
		return Diagnostic{check, "Error", firstDiagnosticLine(err)}
	}
	return Diagnostic{Check: check, State: "OK"}
}

func firstDiagnosticLine(err error) string {
	line, _, _ := strings.Cut(err.Error(), "\n")
	return line
}
