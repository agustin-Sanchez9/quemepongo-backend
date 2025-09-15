package models


type Response struct{
	Sunscreen int `json:"sunscreen"` // 0=no 1=+40min sol 2=+20min sol 3=si
	Glasses   int `json:"glasses"`   // 0=no 1=si
	Umbrella  int `json:"umbrella"`  // 0=no 1=si
	Hat       int `json:"hat"`       // 0=no 1=si
	Jacket    int `json:"jacket"`    // 0=no 1=si
	Hoodie    int `json:"hoodie"`    // 0=no 1=si
	Tshirt    int `json:"tshirt"`    // 0=musculosa 1=corta 2=larga
	Pants     int `json:"pants"`     // 0=corto 1=largo
	Socks     int `json:"socks"`     // 0=no 1=cortas 2=largas
	Footwear int `json:"footwear"`  // 0=ojotas 1=zapatillas 2=botas
}