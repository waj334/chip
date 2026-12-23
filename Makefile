TABLEGEN_CSP ?= tablegen-csp
TABLEGEN_FMT ?= tablegen-fmt

generate-csp:
	$(TABLEGEN_CSP) -in=$(CURDIR)/arm/cortexm/def/platform.td \
					-out=$(CURDIR)/arm/cortexm \
					-I=$(CURDIR)
	TABLEGEN_CSP=$(TABLEGEN_CSP) sh $(CURDIR)/arm/cortexm/platform/st/stm32h7/generate.sh
	$(TABLEGEN_CSP) -in=$(CURDIR)/arm/cortexm/platform/qemu/mps2an500/def/platform.td \
					-out=$(CURDIR)/arm/cortexm/platform/qemu/mps2an500 \
					-I=$(CURDIR)
	$(TABLEGEN_CSP) -in=$(CURDIR)/riscv/platform/qemu/rv32virt/def/platform.td \
					-out=$(CURDIR)/riscv/platform/qemu/rv32virt \
					-I=$(CURDIR)
	$(TABLEGEN_CSP) -in=$(CURDIR)/xtensa/platform/qemu/esp32sim/def/platform.td \
					-out=$(CURDIR)/xtensa/platform/qemu/esp32sim \
					-I=$(CURDIR)
	$(TABLEGEN_CSP) -in=$(CURDIR)/xtensa/platform/qemu/esp32s3sim/def/platform.td \
					-out=$(CURDIR)/xtensa/platform/qemu/esp32s3sim \
					-I=$(CURDIR)
	$(TABLEGEN_CSP) -in=$(CURDIR)/xtensa/platform/qemu/esp32s2sim/def/platform.td \
					-out=$(CURDIR)/xtensa/platform/qemu/esp32s2sim \
					-I=$(CURDIR)
	$(TABLEGEN_CSP) -in=$(CURDIR)/xtensa/platform/espressif/esp32/def/platform.td \
					-out=$(CURDIR)/xtensa/platform/espressif/esp32 \
					-I=$(CURDIR)
	$(TABLEGEN_CSP) -in=$(CURDIR)/xtensa/platform/espressif/esp32s3/def/platform.td \
					-out=$(CURDIR)/xtensa/platform/espressif/esp32s3 \
					-I=$(CURDIR)
	$(TABLEGEN_CSP) -in=$(CURDIR)/xtensa/platform/espressif/esp32s2/def/platform.td \
					-out=$(CURDIR)/xtensa/platform/espressif/esp32s2 \
					-I=$(CURDIR)
	$(TABLEGEN_CSP) -in=$(CURDIR)/arm/cortexm/platform/microchip/atsamd21/def/platform.td \
					-out=$(CURDIR)/arm/cortexm/platform/microchip/atsamd21 \
					-I=$(CURDIR)
	$(TABLEGEN_CSP) -in=$(CURDIR)/arm/cortexm/platform/microchip/atsamx5x/def/platform.td \
					-out=$(CURDIR)/arm/cortexm/platform/microchip/atsamx5x \
					-I=$(CURDIR)
	$(TABLEGEN_CSP) -in=$(CURDIR)/platform/raspberrypi/rp2350/def/platform.td \
					-out=$(CURDIR)/platform/raspberrypi/rp2350 \
					-I=$(CURDIR)
	$(TABLEGEN_CSP) -in=$(CURDIR)/arm/cortexm/platform/nordic/nrf52840/def/platform.td \
					-out=$(CURDIR)/arm/cortexm/platform/nordic/nrf52840 \
					-I=$(CURDIR)
	$(TABLEGEN_CSP) -in=$(CURDIR)/arm/cortexm/platform/nxp/imxrt1062/def/platform.td \
					-out=$(CURDIR)/arm/cortexm/platform/nxp/imxrt1062 \
					-I=$(CURDIR)
	$(TABLEGEN_CSP) -in=$(CURDIR)/arm/cortexm/platform/raspberrypi/rp2040/def/platform.td \
					-out=$(CURDIR)/arm/cortexm/platform/raspberrypi/rp2040 \
					-I=$(CURDIR)
	$(TABLEGEN_CSP) -in=$(CURDIR)/riscv/platform/espressif/esp32c3/def/platform.td \
					-out=$(CURDIR)/riscv/platform/espressif/esp32c3 \
					-I=$(CURDIR)

# Formats every .td file in tablegen-fmt's style.
fmt-td:
	$(TABLEGEN_FMT) -w $(CURDIR)

# Fails, listing them, if any .td file is not formatted.
check-fmt-td:
	@files=$$($(TABLEGEN_FMT) -l $(CURDIR)) || exit 1; \
	if [ -n "$$files" ]; then echo "These files need tablegen-fmt:"; echo "$$files"; exit 1; fi

.PHONY: generate-csp fmt-td check-fmt-td
