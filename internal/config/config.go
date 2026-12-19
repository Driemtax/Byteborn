package config

const (
	WINDOW_WIDTH  = 480
	WINDOW_HEIGHT = 270
	WINDOW_SCALE  = 3

	TPS = 60

	// -----------------
	// --- W O R L D ---
	// -----------------
	TILE_SIZE        = 32 // The width and height of a single tile in pixels
	TILE_WIDTH       = 32
	TILE_WIDTH_HALF  = TILE_WIDTH / 2
	TILE_HEIGHT      = 16
	TILE_HEIGHT_HALF = TILE_HEIGHT / 2
	CHUNK_SIZE       = 16 // The width and height of a single chunk in tiles
	CHUNK_WIDTH      = TILE_SIZE * CHUNK_SIZE
	CHUNK_HEIGHT     = TILE_SIZE * CHUNK_SIZE
	// Noise Generation
	NOISE_FREQUENCY = 0.02
	// Chunk Matrix
	CHUNK_MATRIX_X_AMOUNT = 16
	CHUNK_MATRIX_Y_AMOUNT = 16
	CHUNK_MATRIX_WIDTH    = CHUNK_WIDTH * CHUNK_MATRIX_X_AMOUNT
	CHUNK_MATRIX_HEIGHT   = CHUNK_HEIGHT * CHUNK_MATRIX_Y_AMOUNT
	// Chunk Quad-Tree
	CHUNK_TREE_MAX_DEPTH = 128
	// Camera
	CAMERA_SPEED = 6.0

	// -------------------
	// --- P L A Y E R ---
	// -------------------
	PLAYER_SPEED               = 2.0
	ANIMATION_UPDATE_INTERVALL = 300 // How often the animation updates in ms
	TICK_UPDATE                = TPS * (float64(ANIMATION_UPDATE_INTERVALL) / 1000.0)

	// --------------
	// --- ENTITY ---
	// --------------
	ENTITY_SPEED = 2.0
	// -----------------
	// --- F O N T S ---
	// -----------------
	PRESS_START_2P_SIZE = 8

	// --------------
	// --- ASSETS ---
	// --------------
	TITLE_LOGO_PATH = "assets/title_menu/Title_Monster.png"
)
