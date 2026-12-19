package traffic

// ServiceName is a port's well-known name, or "".
func ServiceName(port int) string { return wellKnown[port] }
