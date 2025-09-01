# quemepongo-backend
backend para la aplicación web QueMePongo. Aplicación que te recomendara como vestirte en función del clima.


## Flujo de funcionamiento
1. Se le pedirá al usuario que ingrese la ubicación sobre la que desea consultar (a determinar como).
2. Como default se le mostrara la respuesta en base al clima actual.
3. Si lo desea puede ingresar márgenes horarios, para distintos días y obtener la respuesta especifica del caso ingresado.


## Api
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