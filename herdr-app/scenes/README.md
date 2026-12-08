# Scenes: Build a theme

Status: format version 0, not frozen; the freeze is Wilco's gate. Keys can still change.

A scene is a folder in `herdr-app\scenes\` that the Station mod draws. The Theme button of the
Station opens the picker: one card per scene listed in `index.json`.

## The folder and the picker

- `index.json` lists the scene folders the picker shows, in this order: Building site, Orbital yard, Site, Office, War room,
  Station. A folder that is not listed stays in the repo and can be shown through the prop `scene`.
- `scene.json` names the scene: `name`, `kind` (`place`), `title`, `blurb` (one line of text for the
  card, 70 characters at most, plain ASCII), `preview` (`preview.png`, 16:9), `place` (`place.json`)
  and `credits` (source and licence of each part).
- Each card shows the preview, the title, the blurb, the credit line and the button
  "Preview with demo agents". One click on the card applies the scene and saves the settings key
  `scene`. The default of that key is `building-site-v2` (the site yard is `site-place`).
- A place is listed only when it passes the listing gate: the naming test (nine of ten sprites named
  right), read shots with the demo cast and the real cast, and vet, tests and `herdr-app check`.
  "Station" (the place) replaces the old scene `station` in the list only when it is listed.

## place.json, the keys as built

The engine in `herdr-app\mods\station\main.js` has no scene name and no part name. Everything a
place is lives in this file. `parts` and `images` list the picture files, `retired_files` the old ones.

- `schema`, `name`, `kind`, `title`, `author`, `licence`, `credits`, `preview`: the identity.
- `tile` (16 px) and `scales` (the whole-number scales 1 to 6 the kit is drawn at, the engine takes the
  largest that fits). `worker_px_1x` is the height of a worker at scale 1.
- `ground`: the day and night ground sheets. `outside`: what lies beyond the edge (space, for a station).
- `edge`: `inset`, the top, side, bottom and corner parts, and the `gate` with its open and shut parts and
  its sign text. `paths`: the walkways. `layout`: gaps, margins and the rule that picks the scale.
- `rooms`: the baked room picture per desk count, day and night, the desk slots, the door, the name board.
- `desk`: where a desk sits, its parts, keyboard, name plate, hit area and the empty-desk part.
- `workers`: the looks (picked by a stable hash), the pose per state, the idle steps at 10 and 60
  minutes and the object for a desk with no agent. `marks`: bubbles, tick, "zzz" and the second mug.
- `landmarks`: each has a part, a size in tiles, a place rule, an order when room is short, `main: true`
  for the one that always stays, and `life`. `props` and `lamps`: small clutter and the light pools.
- `mover`: the small thing that changes spot on the data tick. `nofar`: the cleaning robot, its path
  and lines. `lines` and `gags`: the fixed sayings and the signs tied to a key.
- `ink`: the text colours of boards, small signs and the keyboard. `demo`: the demo cast, three rooms
  and eight desks with every state.

### life keys

A `life` entry names a key the engine works out on the data tick: `any_working`, `all_working`,
`all_idle`, `no_agents`, `burn_high`, `night`, `friday_late`, `done_just_now`, `working_count`,
`december`, `monday_am`, `lunch`, `long_run` and `all_done`. It carries the frames or the swapped part and
a hover text. No timer drives motion. The list is `engine_keys` in `rules.json`.

## Build a place

1. Copy the pattern of `tools\station_atlas\place_site.py`. One script per place writes the kit and
   `place.json`. The shared drawing code is `place_lib.py`: tiles, walls, windows, doors, desks, people
   with poses, bubbles, plates, shadows, light pools, the scale writer and the manifest.
2. Run it with `python -B place_<name>.py`, then `python -B place_<name>.py --check` for the manifest.
3. Write the mock (3440 by 1392 day, 1920 by 1080 day, 3440 night) and read it. Repair, three rounds.
4. Run the naming test: `python -B naming_test.py <kit folder> <out folder> <key file> 3`. A sprite that
   is not named right is redrawn or dropped.
5. Copy the mod and the scene folder to the app home, run `herdr-app check`, and show the place through
   one probe pane of the mod `station` with `{"view":"inspector","demo":true,"scene":"<name>"}`.
6. Add the folder to `index.json` only when the listing gate holds.

The rules of the look: one whole-number scale, walls three tiles high, a worker 22 px at scale 1, doors
that stand, things on a wall hang on the wall, a shadow under things on the floor, at least a third of
the view stays ground, night has light, the name plate and the state word under every desk never overlap.

## Licences

Own drawings only, made by the scripts under `tools\station_atlas`, CC0. A kit from outside needs its
licence file under `tools\station_atlas` and a row in `THIRD-PARTY.md`. Nothing is downloaded by a turn.
No real brand and no known film, game or comic look.
