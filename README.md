# quemepongo-backend
backend para la aplicación web QueMePongo. Aplicación que te recomendara como vestirte en función del clima.


## Flujo de funcionamiento
1. Se le pedirá al usuario que ingrese la ubicación sobre la que desea consultar (a determinar como).
2. Como default se le mostrara la respuesta en base al clima actual.
3. Si lo desea puede ingresar márgenes horarios, para distintos días y obtener la respuesta especifica del caso ingresado.


## API
Por el momento tan solo existe una request posible que es un GET a "/forecast"

Se envian los parametros:
- latitude
- longitude
- day
- hour

El siguiente es un ejemplo de la url completa:

    /forecast?latituded=-34&longitude=-59&day=1&hour=17

El hecho de que day y hour sean enteros es para determinar el indice de la consulta del usuario, el cual se calcula de la forma:

    index = 24*day + hour


## Estructura de la respuesta
Por el momento la estructura de la respuesta es de la forma.

    type Response struct{
	Sunscreen int `json:"sunscreen"` // 0=no 1=si
	Glasses   int `json:"glasses"`   // 0=no 1=si
	Umbrella  int `json:"umbrella"`  // 0=no 1=si
	Hat       int `json:"hat"`       // 0=no 1=si
	Jacket    int `json:"jacket"`    // 0=no 1=si
	Hoodie    int `json:"hoodie"`    // 0=no 1=si
	Tshirt    int `json:"tshirt"`    // 0=musculosa 1=corta 2=larga
	Pants     int `json:"pants"`     // 0=corto 1=largo
	Socks     int `json:"socks"`     // 0=no 1=cortas 2=largas
	Footewear int `json:"footwear"`  // 0=ojotas 1=zapatillas 2=botas
    }

## Condiciones para armar la respuesta

### Determinacion de protector solar
- Si el indice uv es inferior de 5 no es necesario utilizar protector solar.
- Si el indice uv se encuentra entre 5 y 8 se recomienda utilizar protector solar si se estara mas de 60 minutos expuesto al sol.
- Si el indice uv se encuentra entre 9 y 14 se recomienda utilizar protector solar si se estara mas de 30 minutos expuesto al sol.
- Si el indice uv es superior a 14 se recomienda utilizar protector solar si se estara mas de 10 minutos expuesto al sol.

### Determinacion de anteojos y gorro
- Si es de dia y la nubosidad esta por debajo del 20% se recomienda usar anteojos y/o gorro si se estara expuesto al sol.
- En caso contrario no es necesrio utilizarlos.

### Determinacion de paraguas y campera
- Si la probabilidad de precipitacion es superior a 70% y los mm de precipitacion son superiores a 4mm es suficiente para recomendar paraguas.
	- Si la temperatura aparente es inferior a 20 C tambien se recomienda campera.
- Indistintamente de la probabilidad de precipitaciones, si la temperatura aparente es inferior a 10 C se recomienda campera.
- Si la la velocidad de viento e mayor a 20 km/h y la temperatura aparente es inferior a 20 C se recomienda usar campera.

### Determinacion de buzo
- Si la temperatura aparente es inferior a 23 C se recomienda usar buzo.
- Si la la velocidad de viento e mayor a 20 km/h y la temperatura aparente es inferior a 25C se recomienda usar buzo.
- En caso contrario no es necesario.

### Determinacion de remera
- Si la temperatura aparente es superior a 30 C  se recomienda usar musculosa.
- Si la temperatura aparente se encuentra entre 10 y 30 C se recomienda usar remera manga corta.
- Si la temperatura es inferior a 10 C se recomienda usar remera manga larga.

### Determiancion pantalon
- Si la temperatura aparente es superior a 25 C se recomienda usar pantalon corto.
- En caso contrario se recomienda pantalon largo.

### Determinacion de calzado
- Si los mm de precipitacion son superiores a 7mm se recomienda usar botas (o zapatillas si no se tienen botas).
- En caso contrario:
	- Si la temperatura aparente es superior a 30 C se recomienda usar calzado abierto (ojotas, crocs, etc)
	- En caso contrario se recomienda usar zapatillas


### Resumen de condiciones

| Artículo | Condición Lógica |
| :--- | :--- |
| **Protector solar** | `uv_index > 5` |
| **Anteojos** | `is_day = 1` AND `cloud_cover < 20` |
| **Gorro** | `is_day = 1` AND `cloud_cover < 20` |
| **Paraguas** | `precipitation_probability > 70` OR `precipitation > 4.00` |
| **Campera** | `precipitation_probability > 70` OR `temperature < 10` OR `wind_speed > 20` |
| **Buzo** | `temperature < 23` |
| **Remera Larga** | `temperature < 10` |
| **Remera Corta** | `10 < temperature < 30` |
| **Musculosa** | `temperature > 30` |
| **Pantalón Largo** | `temperature < 27` |
| **Pantalón Corto** | `temperature > 27` |
| **Calzado abierto** | `temperature > 30` AND `precipitation_probability < 20` |
| **Zapatillas** | `else` (si no es calzado abierto) |
