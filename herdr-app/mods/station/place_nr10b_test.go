package station

// Turn NR.10b: the prop "scene" of the Station sets the shared value znd.scene when that scene folder
// exists, listed or not, as the prop "demo" does for the demo. Written before the code. No JavaScript
// runs here: main.js and RECIPE.md are read as source.

import (
	"strings"
	"testing"
)

func TestScenePropSetsTheSharedScene(t *testing.T) {
	src := readFile(t, "main.js")
	init := funcBody(t, src, "\n  init(")
	if !strings.Contains(init, "given.scene") || !strings.Contains(init, "checking()") {
		t.Errorf("init must read given.scene and stay off while herdr-app check loads the mod")
	}
	if !strings.Contains(init, "sceneFromProp(") {
		t.Errorf("init must call sceneFromProp")
	}
	body := funcBody(t, src, "\n  async sceneFromProp(")
	if !strings.Contains(body, "SCENE_NAME.test(") {
		t.Errorf("sceneFromProp must check the name against SCENE_NAME")
	}
	if !strings.Contains(body, `"/scenes/" + name + "/scene.json"`) {
		t.Errorf("sceneFromProp must look for the scene folder itself (scene.json)")
	}
	if !strings.Contains(body, "setShared(SCENE_SLOT, name)") {
		t.Errorf("sceneFromProp must set the shared value znd.scene")
	}
	if strings.Contains(body, "index.json") {
		t.Errorf("sceneFromProp must not need the scene to be listed in index.json")
	}
	if strings.Contains(body, "writeTextFile") {
		t.Errorf("the prop scene must not write a file (the saved setting stays as it is)")
	}
}

func TestRecipeSaysTheScenePropSetsTheScene(t *testing.T) {
	r := readFile(t, "RECIPE.md")
	if !strings.Contains(r, "props.scene") {
		t.Errorf("RECIPE.md must say that props.scene sets the shared value znd.scene")
	}
}
