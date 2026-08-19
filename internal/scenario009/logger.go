package scenario009

type Logger struct{ tenants []string }

func (l *Logger) Later(r *Req) { l.tenants = append(l.tenants, r.Tenant) }
func (l *Logger) Last() string {
	if len(l.tenants) == 0 {
		return ""
	}
	return l.tenants[len(l.tenants)-1]
}
