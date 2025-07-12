.PHONY:= help
.DEFAULT_GOAL:= help

scratchpad: build ## Assemble the scratchpad and disassemble it
	@nasm debug/scratchpad.asm
	$(build_target) ./debug/scratchpad

listings_dir=./listings/part_1
listing-37: build ## Disassemble listing 37
	$(build_target) $(listings_dir)/listing_0037_single_register_mov

listing-38: build ## Disassemble listing 38
	$(build_target) $(listings_dir)/listing_0038_many_register_mov

listing-39: build ## Disassemble listing 39
	$(build_target) $(listings_dir)/listing_0039_more_movs

listing-40: build ## Disassemble listing 40
	$(build_target) $(listings_dir)/listing_0040_challenge_movs

listing-41: build ## Disassemble listing 41
	$(build_target) $(listings_dir)/listing_0041_add_sub_cmp_jnz

listing-42: build ## Disassemble listing 42
	$(build_target) $(listings_dir)/listing_0042_completionist_decode

listings: listing-37 listing-38 listing-39 listing-40 listing-41 listing-42 ## Disassemble all listings

build_target=./build/dasm
source_files=$(shell find . -iname "*.go")
build: $(source_files) ## Build the disassembler
	mkdir -p build
	go build -o build/dasm .

test: ## Run all tests
	go test ./...

help: ## Print this help menu
	@grep -hE '^[A-Za-z0-9_ \-]*?:.*##.*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

