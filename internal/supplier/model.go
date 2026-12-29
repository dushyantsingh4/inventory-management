package supplier

type Supplier struct {
	CompanyName   string `json:"companyName"`
	ContactPerson string `json:"contactPerson"`
	Email         string `json:"email"`
	PhoneNumber   string `json:"phoneNumber"`
	Address       string `json:"address"`
	GSTIN         string `json:"gstin"`
	Status        bool   `json:"status"`
}
