TABLEGEN_CSP ?= tablegen-csp

generate-csp:
	$(TABLEGEN_CSP) -in=$(CURDIR)/arm/cortexm/platform/st/stm32h7x7/cm7/def/platform.td \
					-out=$(CURDIR)/arm/cortexm/platform/st/stm32h7x7/cm7 \
					-I=$(CURDIR)
	$(TABLEGEN_CSP) -in=$(CURDIR)/arm/cortexm/platform/qemu/mps2an500/def/platform.td \
					-out=$(CURDIR)/arm/cortexm/platform/qemu/mps2an500 \
					-I=$(CURDIR)
	$(TABLEGEN_CSP) -in=$(CURDIR)/arm/cortexm/platform/mcp/atsamd21/def/platform.td \
					-out=$(CURDIR)/arm/cortexm/platform/mcp/atsamd21 \
					-I=$(CURDIR)
	$(TABLEGEN_CSP) -in=$(CURDIR)/arm/cortexm/platform/mcp/atsamx5x/def/platform.td \
					-out=$(CURDIR)/arm/cortexm/platform/mcp/atsamx5x \
					-I=$(CURDIR)

