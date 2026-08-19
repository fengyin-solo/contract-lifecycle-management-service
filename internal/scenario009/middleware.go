package scenario009

func Fill(r *Req, tenant, code string) {
	if tenant != "" {
		r.Tenant = tenant
	}
	r.Code = code
}
