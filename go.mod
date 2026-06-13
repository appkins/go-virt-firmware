module github.com/appkins/go-virt-firmware

go 1.24

toolchain go1.24.1

require "github.com/appkins/go-virt-firmware/pkg/efi/efivar" v0.0.0
replace "github.com/appkins/go-virt-firmware/pkg/efi/efivar" v0.0.0 => ./pkg/efi/efivar