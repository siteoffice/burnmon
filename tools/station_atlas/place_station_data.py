# The data of the station place (night run NR, turn NR.20, step P.3, brief 5.3): the landmark list with its anchors
# and life keys, the module rooms, the demo cast and the place dict that becomes place.json. place_station_kit.py
# draws the parts and writes the files. The engine in herdr-app\mods\station\main.js knows no scene name and no
# part name, everything the station is lives here. Own drawings, no pack. LF, pure ASCII.
import place_lib as L
import place_station_art as S
import place_station_bay as BAY
import place_station_more as MR

T = L.T
FOLDER = 'station-place'
MOCK = 'C:/ZND/10_holding/04_assets/2026-12-06_station-place_mock_1920.png'
ITEMS = {'R2': ['window', 'control panels', 'hydroponics rack', 'wall clock'],
         'R4': ['window', 'control panels', 'hydroponics rack', 'lockers', 'wall clock']}
SIZES = {'R2': (10, S.ROOM_T, 1), 'R4': (17, S.ROOM_T, 2)}
LOOKS = 4


def crate_friday():
    return MR.crate_friday()


def landmark_defs():
    """name, stem, drawing, tiles, order, anchors, extras. Anchors are refs of the engine (left, right, top, bottom,
    centre, gate, each with +n or -n tiles). The rooms of a one row plan stand low, so the open deck is the band
    above them and the two sides."""
    def a(x, y):
        return {'row': [x, y], 'rows': [x, y]}
    return [
        ('robot arm', 'arm', None, (12, 4), 1, a('centre-6', 'top+1'),
         {'main': True, 'hover': 'arm', 'frames': 2, 'frame_key': 'any_working'}),
        ('gravity ring', 'ring', None, (5, 5), 2, a('left+1', 'top+8'),
         {'hover': 'ring', 'frames': 2, 'frame_key': 'all_working'}),
        ('reactor', 'reactor', lambda: MR.reactor(False), (3, 4), 3, a('centre+8', 'top+1'),
         {'hover': 'reactor', 'vent': True}),
        ('coffee machine', 'coffee', MR.coffee, (2, 2), 4, a('left+7', 'top+1'), {'hover': 'coffee'}),
        ('glass dome', 'dome', MR.dome, (4, 3), 5, a('left+10', 'top+1'), {'hover': 'dome'}),
        ('escape pod', 'pod', MR.pod, (3, 3), 6, a('right-4', 'top+5'), {'hover': 'pod'}),
        ('legacy bin', 'bin', MR.bin_legacy, (2, 2), 7, a('centre+13', 'top+1'), {'hover': 'legacy'}),
        ('second airlock', 'airlock2', MR.airlock2, (2, 3), 8, a('right-4', 'top+12'), {'hover': 'airlock2'}),
        ('dish antenna', 'dish', MR.dish, (3, 3), 9, a('left+15', 'top+1'), {'hover': 'dish'}),
        ('hull crack', 'crack', MR.crack, (3, 2), 10, a('left+1', 'top+1'), {'hover': 'crack'}),
        ('window drone', 'drone', MR.drone, (3, 2), 11, a('right-4', 'top+1'), {'hover': 'drone'}),
        ('tower one', 'tower', lambda: (BAY.tower(True), []), (2, 3), 12, a('left+1', 'top+4'), {'tint': True}),
        ('tower two', 'tower', lambda: (BAY.tower(True), []), (2, 3), 13, a('right-3', 'top+9'), {'tint': True}),
        ('med cot', 'cot', MR.cot, (3, 2), 14, a('left+1', 'top+14'), {'hover': 'cot'}),
        ('suit rack', 'rack', MR.suit_rack, (2, 3), 15, a('right-3', 'top+15'), {'hover': 'rack'}),
        ('supply boxes', 'supply', MR.supply_crates, (2, 2), 16, a('left+1', 'bottom-4'), {}),
        ('workbench', 'bench', MR.workbench, (3, 2), 17, a('left+4', 'bottom-4'), {}),
        ('cargo boxes', 'cargo', MR.cargo, (3, 2), 18, a('left+8', 'bottom-4'), {'hover': 'archive'}),
        ('pipes', 'pipes', MR.pipes, (3, 1), 19, a('centre-8', 'bottom-3'), {}),
        ('cargo cart', 'cart', MR.cart, (3, 2), 20, a('right-12', 'bottom-4'), {}),
        ('docking board', 'dock', MR.dock_board, (6, 2), 21, a('gate+5', 'bottom-4'),
         {'role': 'gate_sign', 'hover': 'dock', 'night': False}),
        ('deploy box', 'friday', crate_friday, (2, 2), 22, a('gate-8', 'bottom-4'),
         {'when': 'friday_late', 'hover': 'friday_deploy', 'night': False}),
    ]


def rooms(rdata):
    out = []
    for size in ('R2', 'R4'):
        c = rdata[size]
        n = c['desks']
        slots = [[32 + (i // 2) * 128 + (i % 2) * 48, (1 + S.WALL_T) * T] for i in range(n)]
        out.append({'desks': n, 'w': c['w'], 'h': c['h'], 'wall': c['wall'], 'slots': slots, 'door_x': c['door_x'],
                    'door_w': 32, 'board': c['board'],
                    'picture': {'day': 'room_' + size, 'night': 'room_%s_night' % size},
                    'door_glow': {'part': 'glow_door', 'dx': -8, 'dy': 0}, 'furniture': []})
    return out


def _d(plate, agent, status, mins, addr):
    return {'plate': plate, 'agent': agent, 'status': status, 'mins': mins, 'addr': 'demo:%d' % addr}


DEMO_ROOMS = [
    {'name': 'burnmon', 'desks': [_d('Claude Code', True, 'working', 0, 1), _d('Codex', True, 'working', 0, 2),
                                  _d('Copilot CLI', True, 'blocked', 4, 3), _d('Claude Code 2', True, 'done', 0, 4)]},
    {'name': 'groundwork', 'desks': [_d('Claude Code', True, 'idle', 14, 5), _d('Hermes', True, 'idle', 75, 6)]},
    {'name': 'website', 'desks': [_d('pwsh', False, '', 0, 7), _d('Claude Code', True, 'blocked', 1, 8)]},
]

GAGS = {
    'friday_deploy': 'do not deploy', 'shut_lock': 'back in 5 min (since HH:MM)',
    'arm': 'the arm works while an agent works', 'ring': 'the ring spins while every agent works',
    'reactor': 'the reactor vents at a high burn', 'reactor_vent': 'the burn is high: the reactor vents',
    'archive': 'ARCHIVE', 'pod': 'out of order', 'legacy': 'legacy', 'crack': 'technical debt',
    'dock': 'days since the last force push: 0', 'drone': 'a drone cleans the porthole',
    'airlock2': 'do not open (again)', 'sock': 'the lost sock floats now and then', 'dish': 'dish antenna',
    'dome': 'tomatoes', 'coffee': 'a blob of coffee floats above the cup', 'cot': 'med bay', 'rack': 'spare suits',
    'night': 'the dark side: blue low light',
}
