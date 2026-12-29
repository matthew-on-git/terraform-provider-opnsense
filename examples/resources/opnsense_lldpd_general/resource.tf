resource "opnsense_firmware_plugin" "lldpd" {
  name = "os-lldpd"
}

resource "opnsense_lldpd_general" "discovery" {
  enabled   = true
  interface = "igc0"

  depends_on = [opnsense_firmware_plugin.lldpd]
}
