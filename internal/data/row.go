package data

// Row is one FOFA result row for the UI.
type Row struct {
	Num             int    `json:"num"`
	Host            string `json:"host"`
	Title           string `json:"title"`
	IP              string `json:"ip"`
	Domain          string `json:"domain"`
	Port            int    `json:"port"`
	Protocol        string `json:"protocol"`
	Server          string `json:"server"`
	OS              string `json:"os"`
	ICP             string `json:"icp"`
	Product         string `json:"product"`
	Fid             string `json:"fid"`
	CertCN          string `json:"certCN"`
	CertOrg         string `json:"certOrg"`
	LastUpdateTime  string `json:"lastUpdateTime"`
	Sources         string `json:"sources"` // FOFA / Quake / FOFA+Quake
	Link            string `json:"link,omitempty"` // FOFA link field (export urls sheet)
}