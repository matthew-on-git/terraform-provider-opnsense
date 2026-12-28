# Forward HTTPS traffic from WAN to an internal web server
resource "opnsense_firewall_nat_port_forward" "web_https" {
  interfaces       = ["wan", "opt1"]
  protocol         = "tcp"
  destination_net  = "wanip"
  destination_port = "443"
  target           = "10.0.0.10"
  local_port       = "443"
  description      = "HTTPS to web server"
}

# Match a port without redirecting it. No RDR requires an empty target and local port.
resource "opnsense_firewall_nat_port_forward" "no_rdr" {
  interfaces              = ["wan"]
  protocol                = "tcp"
  destination_net         = "wanip"
  destination_port        = "8080"
  no_redirect             = true
  target                  = ""
  local_port              = ""
  filter_rule_association = "pass"
  description             = "Do not redirect 8080"
}

# Forward SSH on a non-standard port to an internal server
resource "opnsense_firewall_nat_port_forward" "ssh" {
  interface        = "wan"
  protocol         = "tcp"
  destination_net  = "wanip"
  destination_port = "2222"
  target           = "10.0.0.20"
  local_port       = "22"
  description      = "SSH to management server"
  log              = true
}
