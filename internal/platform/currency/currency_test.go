package currency_test

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"github.com/yuno-payments/yuno-go-utils-lib/iso/currency"
)

func TestGetCurrency(t *testing.T) {
	tt := []struct {
		name string
		code string
		want currency.Currency
	}{
		{
			name: "Given AED code and return currency",
			code: "AED",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "784",
				Code:        "AED",
				Description: "United Arab Emirates dirham",
			},
		},
		{
			name: "Given AFN code and return currency",
			code: "AFN",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "971",
				Code:        "AFN",
				Description: "Afghan afghani",
			},
		},
		{
			name: "Given ALL code and return currency",
			code: "ALL",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "008",
				Code:        "ALL",
				Description: "Albanian lek",
			},
		},
		{
			name: "Given AMD code and return currency",
			code: "AMD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "051",
				Code:        "AMD",
				Description: "Armenian dram",
			},
		},
		{
			name: "Given ANG code and return currency",
			code: "ANG",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "532",
				Code:        "ANG",
				Description: "Netherlands Antillean guilder",
			},
		},
		{
			name: "Given AOA code and return currency",
			code: "AOA",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "973",
				Code:        "AOA",
				Description: "Angolan kwanza",
			},
		},
		{
			name: "Given ARS code and return currency",
			code: "ARS",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "032",
				Code:        "ARS",
				Description: "Argentine peso",
			},
		},
		{
			name: "Given AUD code and return currency",
			code: "AUD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "036",
				Code:        "AUD",
				Description: "Australian dollar",
			},
		},
		{
			name: "Given AWG code and return currency",
			code: "AWG",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "533",
				Code:        "AWG",
				Description: "Aruban florin",
			},
		},
		{
			name: "Given AZN code and return currency",
			code: "AZN",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "944",
				Code:        "AZN",
				Description: "Azerbaijani manat",
			},
		},
		{
			name: "Given BAM code and return currency",
			code: "BAM",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "977",
				Code:        "BAM",
				Description: "Bosnia and Herzegovina convertible mark",
			},
		},
		{
			name: "Given BBD code and return currency",
			code: "BBD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "052",
				Code:        "BBD",
				Description: "Barbados dollar",
			},
		},
		{
			name: "Given BDT code and return currency",
			code: "BDT",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "050",
				Code:        "BDT",
				Description: "Bangladeshi taka",
			},
		},
		{
			name: "Given BGN code and return currency",
			code: "BGN",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "975",
				Code:        "BGN",
				Description: "Bulgarian lev",
			},
		},
		{
			name: "Given BHD code and return currency",
			code: "BHD",
			want: currency.Currency{
				Decimals:    3,
				Factor:      1000,
				Num:         "048",
				Code:        "BHD",
				Description: "Bahraini dinar",
			},
		},
		{
			name: "Given BIF code and return currency",
			code: "BIF",
			want: currency.Currency{
				Decimals:    0,
				Factor:      1,
				Num:         "108",
				Code:        "BIF",
				Description: "Burundian franc",
			},
		},
		{
			name: "Given BMD code and return currency",
			code: "BMD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "060",
				Code:        "BMD",
				Description: "Bermudian dollar",
			},
		},
		{
			name: "Given BND code and return currency",
			code: "BND",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "096",
				Code:        "BND",
				Description: "Brunei dollar",
			},
		},
		{
			name: "Given BOB code and return currency",
			code: "BOB",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "068",
				Code:        "BOB",
				Description: "Boliviano",
			},
		},
		{
			name: "Given BOV code and return currency",
			code: "BOV",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "984",
				Code:        "BOV",
				Description: "Bolivian Mvdol (funds code)",
			},
		},
		{
			name: "Given BRL code and return currency",
			code: "BRL",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "986",
				Code:        "BRL",
				Description: "Brazilian real",
			},
		},
		{
			name: "Given BSD code and return currency",
			code: "BSD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "044",
				Code:        "BSD",
				Description: "Bahamian dollar",
			},
		},
		{
			name: "Given BTN code and return currency",
			code: "BTN",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "064",
				Code:        "BTN",
				Description: "Bhutanese ngultrum",
			},
		},
		{
			name: "Given BWP code and return currency",
			code: "BWP",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "072",
				Code:        "BWP",
				Description: "Botswana pula",
			},
		},
		{
			name: "Given BYN code and return currency",
			code: "BYN",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "933",
				Code:        "BYN",
				Description: "Belarusian ruble",
			},
		},
		{
			name: "Given BZD code and return currency",
			code: "BZD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "084",
				Code:        "BZD",
				Description: "Belize dollar",
			},
		},
		{
			name: "Given CDF code and return currency",
			code: "CDF",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "976",
				Code:        "CDF",
				Description: "Congolese franc",
			},
		},
		{
			name: "Given CHE code and return currency",
			code: "CHE",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "947",
				Code:        "CHE",
				Description: "WIR euro",
			},
		},
		{
			name: "Given CHF code and return currency",
			code: "CHF",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "756",
				Code:        "CHF",
				Description: "Swiss franc",
			},
		},
		{
			name: "Given CHW code and return currency",
			code: "CHW",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "948",
				Code:        "CHW",
				Description: "WIR franc",
			},
		},
		{
			name: "Given CLF code and return currency",
			code: "CLF",
			want: currency.Currency{
				Decimals:    4,
				Factor:      10000,
				Num:         "990",
				Code:        "CLF",
				Description: "Unidad de Fomento",
			},
		},
		{
			name: "Given CLP code and return currency",
			code: "CLP",
			want: currency.Currency{
				Decimals:    0,
				Factor:      1,
				Num:         "152",
				Code:        "CLP",
				Description: "Chilean peso",
			},
		},
		{
			name: "Given CNY code and return currency",
			code: "CNY",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "156",
				Code:        "CNY",
				Description: "Renminbi",
			},
		},
		{
			name: "Given COP code and return currency",
			code: "COP",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "170",
				Code:        "COP",
				Description: "Colombian peso",
			},
		},
		{
			name: "Given COU code and return currency",
			code: "COU",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "970",
				Code:        "COU",
				Description: "Unidad de Valor Real",
			},
		},
		{
			name: "Given CRC code and return currency",
			code: "CRC",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "188",
				Code:        "CRC",
				Description: "Costa Rican colon",
			},
		},
		{
			name: "Given CUC code and return currency",
			code: "CUC",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "931",
				Code:        "CUC",
				Description: "Cuban convertible peso",
			},
		},
		{
			name: "Given CUP code and return currency",
			code: "CUP",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "192",
				Code:        "CUP",
				Description: "Cuban peso",
			},
		},
		{
			name: "Given CVE code and return currency",
			code: "CVE",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "132",
				Code:        "CVE",
				Description: "Cape Verdean escudo",
			},
		},
		{
			name: "Given CZK code and return currency",
			code: "CZK",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "203",
				Code:        "CZK",
				Description: "Czech koruna",
			},
		},
		{
			name: "Given DJF code and return currency",
			code: "DJF",
			want: currency.Currency{
				Decimals:    0,
				Factor:      1,
				Num:         "262",
				Code:        "DJF",
				Description: "Djiboutian franc",
			},
		},
		{
			name: "Given DKK code and return currency",
			code: "DKK",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "208",
				Code:        "DKK",
				Description: "Danish krone",
			},
		},
		{
			name: "Given DOP code and return currency",
			code: "DOP",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "214",
				Code:        "DOP",
				Description: "Dominican peso",
			},
		},
		{
			name: "Given DZD code and return currency",
			code: "DZD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "012",
				Code:        "DZD",
				Description: "Algerian dinar",
			},
		},
		{
			name: "Given EGP code and return currency",
			code: "EGP",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "818",
				Code:        "EGP",
				Description: "Egyptian pound",
			},
		},
		{
			name: "Given ERN code and return currency",
			code: "ERN",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "232",
				Code:        "ERN",
				Description: "Eritrean nakfa",
			},
		},
		{
			name: "Given ETB code and return currency",
			code: "ETB",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "230",
				Code:        "ETB",
				Description: "Ethiopian birr",
			},
		},
		{
			name: "Given EUR code and return currency",
			code: "EUR",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "978",
				Code:        "EUR",
				Description: "Euro",
			},
		},
		{
			name: "Given FJD code and return currency",
			code: "FJD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "242",
				Code:        "FJD",
				Description: "Fiji dollar",
			},
		},
		{
			name: "Given FKP code and return currency",
			code: "FKP",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "238",
				Code:        "FKP",
				Description: "Falkland Islands pound",
			},
		},
		{
			name: "Given GBP code and return currency",
			code: "GBP",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "826",
				Code:        "GBP",
				Description: "Pound sterling",
			},
		},
		{
			name: "Given GEL code and return currency",
			code: "GEL",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "981",
				Code:        "GEL",
				Description: "Georgian lari",
			},
		},
		{
			name: "Given GHS code and return currency",
			code: "GHS",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "936",
				Code:        "GHS",
				Description: "Ghanaian cedi",
			},
		},
		{
			name: "Given GIP code and return currency",
			code: "GIP",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "292",
				Code:        "GIP",
				Description: "Gibraltar pound",
			},
		},
		{
			name: "Given GMD code and return currency",
			code: "GMD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "270",
				Code:        "GMD",
				Description: "Gambian dalasi",
			},
		},
		{
			name: "Given GNF code and return currency",
			code: "GNF",
			want: currency.Currency{
				Decimals:    0,
				Factor:      1,
				Num:         "324",
				Code:        "GNF",
				Description: "Guinean franc",
			},
		},
		{
			name: "Given GTQ code and return currency",
			code: "GTQ",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "320",
				Code:        "GTQ",
				Description: "Guatemalan quetzal",
			},
		},
		{
			name: "Given GYD code and return currency",
			code: "GYD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "328",
				Code:        "GYD",
				Description: "Guyanese dollar",
			},
		},
		{
			name: "Given HKD code and return currency",
			code: "HKD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "344",
				Code:        "HKD",
				Description: "Hong Kong dollar",
			},
		},
		{
			name: "Given HNL code and return currency",
			code: "HNL",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "340",
				Code:        "HNL",
				Description: "Honduran lempira",
			},
		},
		{
			name: "Given HTG code and return currency",
			code: "HTG",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "332",
				Code:        "HTG",
				Description: "Haitian gourde",
			},
		},
		{
			name: "Given HUF code and return currency",
			code: "HUF",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "348",
				Code:        "HUF",
				Description: "Hungarian forint",
			},
		},
		{
			name: "Given IDR code and return currency",
			code: "IDR",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "360",
				Code:        "IDR",
				Description: "Indonesian rupiah",
			},
		},
		{
			name: "Given ILS code and return currency",
			code: "ILS",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "376",
				Code:        "ILS",
				Description: "Israeli new shekel",
			},
		},
		{
			name: "Given INR code and return currency",
			code: "INR",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "356",
				Code:        "INR",
				Description: "Indian rupee",
			},
		},
		{
			name: "Given IQD code and return currency",
			code: "IQD",
			want: currency.Currency{
				Decimals:    3,
				Factor:      1000,
				Num:         "368",
				Code:        "IQD",
				Description: "Iraqi dinar",
			},
		},
		{
			name: "Given IRR code and return currency",
			code: "IRR",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "364",
				Code:        "IRR",
				Description: "Iranian rial",
			},
		},
		{
			name: "Given ISK code and return currency",
			code: "ISK",
			want: currency.Currency{
				Decimals:    0,
				Factor:      1,
				Num:         "352",
				Code:        "ISK",
				Description: "Icelandic króna",
			},
		},
		{
			name: "Given JMD code and return currency",
			code: "JMD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "388",
				Code:        "JMD",
				Description: "Jamaican dollar",
			},
		},
		{
			name: "Given JOD code and return currency",
			code: "JOD",
			want: currency.Currency{
				Decimals:    3,
				Factor:      1000,
				Num:         "400",
				Code:        "JOD",
				Description: "Jordanian dinar",
			},
		},
		{
			name: "Given JPY code and return currency",
			code: "JPY",
			want: currency.Currency{
				Decimals:    0,
				Factor:      1,
				Num:         "392",
				Code:        "JPY",
				Description: "Japanese yen",
			},
		},
		{
			name: "Given KES code and return currency",
			code: "KES",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "404",
				Code:        "KES",
				Description: "Kenyan shilling",
			},
		},
		{
			name: "Given KGS code and return currency",
			code: "KGS",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "417",
				Code:        "KGS",
				Description: "Kyrgyzstani som",
			},
		},
		{
			name: "Given KHR code and return currency",
			code: "KHR",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "116",
				Code:        "KHR",
				Description: "Cambodian riel",
			},
		},
		{
			name: "Given KMF code and return currency",
			code: "KMF",
			want: currency.Currency{
				Decimals:    0,
				Factor:      1,
				Num:         "174",
				Code:        "KMF",
				Description: "Comoro franc",
			},
		},
		{
			name: "Given KPW code and return currency",
			code: "KPW",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "408",
				Code:        "KPW",
				Description: "North Korean won",
			},
		},
		{
			name: "Given KRW code and return currency",
			code: "KRW",
			want: currency.Currency{
				Decimals:    0,
				Factor:      1,
				Num:         "410",
				Code:        "KRW",
				Description: "South Korean won",
			},
		},
		{
			name: "Given KWD code and return currency",
			code: "KWD",
			want: currency.Currency{
				Decimals:    3,
				Factor:      1000,
				Num:         "414",
				Code:        "KWD",
				Description: "Kuwaiti dinar",
			},
		},
		{
			name: "Given KYD code and return currency",
			code: "KYD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "136",
				Code:        "KYD",
				Description: "Cayman Islands dollar",
			},
		},
		{
			name: "Given KZT code and return currency",
			code: "KZT",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "398",
				Code:        "KZT",
				Description: "Kazakhstani tenge",
			},
		},
		{
			name: "Given LAK code and return currency",
			code: "LAK",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "418",
				Code:        "LAK",
				Description: "Lao kip",
			},
		},
		{
			name: "Given LBP code and return currency",
			code: "LBP",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "422",
				Code:        "LBP",
				Description: "Lebanese pound",
			},
		},
		{
			name: "Given LKR code and return currency",
			code: "LKR",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "144",
				Code:        "LKR",
				Description: "Sri Lankan rupee",
			},
		},
		{
			name: "Given LRD code and return currency",
			code: "LRD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "430",
				Code:        "LRD",
				Description: "Liberian dollar",
			},
		},
		{
			name: "Given LSL code and return currency",
			code: "LSL",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "426",
				Code:        "LSL",
				Description: "Lesotho loti",
			},
		},
		{
			name: "Given LYD code and return currency",
			code: "LYD",
			want: currency.Currency{
				Decimals:    3,
				Factor:      1000,
				Num:         "434",
				Code:        "LYD",
				Description: "Libyan dinar",
			},
		},
		{
			name: "Given MAD code and return currency",
			code: "MAD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "504",
				Code:        "MAD",
				Description: "Moroccan dirham",
			},
		},
		{
			name: "Given MDL code and return currency",
			code: "MDL",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "498",
				Code:        "MDL",
				Description: "Moldovan leu",
			},
		},
		{
			name: "Given MGA code and return currency",
			code: "MGA",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "969",
				Code:        "MGA",
				Description: "Malagasy ariary",
			},
		},
		{
			name: "Given MKD code and return currency",
			code: "MKD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "807",
				Code:        "MKD",
				Description: "Macedonian denar",
			},
		},
		{
			name: "Given MMK code and return currency",
			code: "MMK",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "104",
				Code:        "MMK",
				Description: "Myanmar kyat",
			},
		},
		{
			name: "Given MNT code and return currency",
			code: "MNT",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "496",
				Code:        "MNT",
				Description: "Mongolian tögrög",
			},
		},
		{
			name: "Given MOP code and return currency",
			code: "MOP",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "446",
				Code:        "MNT",
				Description: "Macanese pataca",
			},
		},
		{
			name: "Given MRU code and return currency",
			code: "MRU",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "929",
				Code:        "MRU",
				Description: "Mauritanian ouguiya",
			},
		},
		{
			name: "Given MUR code and return currency",
			code: "MUR",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "480",
				Code:        "MUR",
				Description: "Mauritian rupee",
			},
		},
		{
			name: "Given MVR code and return currency",
			code: "MVR",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "462",
				Code:        "MVR",
				Description: "Maldivian rufiyaa",
			},
		},
		{
			name: "Given MWK code and return currency",
			code: "MWK",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "454",
				Code:        "MWK",
				Description: "Malawian kwacha",
			},
		},
		{
			name: "Given MXN code and return currency",
			code: "MXN",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "484",
				Code:        "MXN",
				Description: "Mexican peso",
			},
		},
		{
			name: "Given MXV code and return currency",
			code: "MXV",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "979",
				Code:        "MXV",
				Description: "Mexican Unidad de Inversion",
			},
		},
		{
			name: "Given MZN code and return currency",
			code: "MZN",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "943",
				Code:        "MZN",
				Description: "Mozambican metical",
			},
		},
		{
			name: "Given NAD code and return currency",
			code: "NAD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "516",
				Code:        "NAD",
				Description: "Namibian dollar",
			},
		},
		{
			name: "Given NGN code and return currency",
			code: "NGN",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "566",
				Code:        "NGN",
				Description: "Nigerian naira",
			},
		},
		{
			name: "Given NIO code and return currency",
			code: "NIO",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "558",
				Code:        "NIO",
				Description: "Nicaraguan córdoba",
			},
		},
		{
			name: "Given NOK code and return currency",
			code: "NOK",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "578",
				Code:        "NOK",
				Description: "Norwegian krone",
			},
		},
		{
			name: "Given NPR code and return currency",
			code: "NPR",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "524",
				Code:        "NPR",
				Description: "Nepalese rupee",
			},
		},
		{
			name: "Given NZD code and return currency",
			code: "NZD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "554",
				Code:        "NZD",
				Description: "New Zealand dollar",
			},
		},
		{
			name: "Given OMR code and return currency",
			code: "OMR",
			want: currency.Currency{
				Decimals:    3,
				Factor:      1000,
				Num:         "512",
				Code:        "OMR",
				Description: "Omani rial",
			},
		},
		{
			name: "Given PAB code and return currency",
			code: "PAB",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "590",
				Code:        "PAB",
				Description: "Panamanian balboa",
			},
		},
		{
			name: "Given PEN code and return currency",
			code: "PEN",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "604",
				Code:        "PEN",
				Description: "Peruvian sol",
			},
		},
		{
			name: "Given PGK code and return currency",
			code: "PGK",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "598",
				Code:        "PGK",
				Description: "Papua New Guinean kina",
			},
		},
		{
			name: "Given PHP code and return currency",
			code: "PHP",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "608",
				Code:        "PHP",
				Description: "Philippine peso",
			},
		},
		{
			name: "Given PKR code and return currency",
			code: "PKR",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "586",
				Code:        "PKR",
				Description: "Pakistani rupee",
			},
		},
		{
			name: "Given PLN code and return currency",
			code: "PLN",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "985",
				Code:        "PLN",
				Description: "Polish złoty",
			},
		},
		{
			name: "Given PLN code and return currency",
			code: "PLN",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "985",
				Code:        "PLN",
				Description: "Polish złoty",
			},
		},
		{
			name: "Given PYG code and return currency",
			code: "PYG",
			want: currency.Currency{
				Decimals:    0,
				Factor:      1,
				Num:         "600",
				Code:        "PYG",
				Description: "Paraguayan guaraní",
			},
		},
		{
			name: "Given QAR code and return currency",
			code: "QAR",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "634",
				Code:        "QAR",
				Description: "Qatari riyal",
			},
		},
		{
			name: "Given RON code and return currency",
			code: "RON",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "946",
				Code:        "RON",
				Description: "Romanian leu",
			},
		},
		{
			name: "Given RSD code and return currency",
			code: "RSD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "941",
				Code:        "RSD",
				Description: "Serbian dinar",
			},
		},
		{
			name: "Given RUB code and return currency",
			code: "RUB",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "643",
				Code:        "RUB",
				Description: "Russian ruble",
			},
		},
		{
			name: "Given RWF code and return currency",
			code: "RWF",
			want: currency.Currency{
				Decimals:    0,
				Factor:      1,
				Num:         "646",
				Code:        "RWF",
				Description: "Rwandan franc",
			},
		},
		{
			name: "Given SAR code and return currency",
			code: "SAR",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "682",
				Code:        "SAR",
				Description: "Saudi riyal",
			},
		},
		{
			name: "Given SBD code and return currency",
			code: "SBD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "090",
				Code:        "SBD",
				Description: "Solomon Islands dollar",
			},
		},
		{
			name: "Given SCR code and return currency",
			code: "SCR",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "690",
				Code:        "SCR",
				Description: "Seychelles rupee",
			},
		},
		{
			name: "Given SDG code and return currency",
			code: "SDG",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "938",
				Code:        "SDG",
				Description: "Sudanese pound",
			},
		},
		{
			name: "Given SEK code and return currency",
			code: "SEK",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "752",
				Code:        "SEK",
				Description: "Swedish krona",
			},
		},
		{
			name: "Given SGD code and return currency",
			code: "SGD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "702",
				Code:        "SGD",
				Description: "Singapore dollar",
			},
		},
		{
			name: "Given SHP code and return currency",
			code: "SHP",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "654",
				Code:        "SHP",
				Description: "Saint Helena pound",
			},
		},
		{
			name: "Given SLE code and return currency",
			code: "SLE",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "925",
				Code:        "SLE",
				Description: "Sierra Leonean leone",
			},
		},
		{
			name: "Given SLL code and return currency",
			code: "SLL",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "694",
				Code:        "SLL",
				Description: "Sierra Leonean leone (old leone)",
			},
		},
		{
			name: "Given SOS code and return currency",
			code: "SOS",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "706",
				Code:        "SOS",
				Description: "Somali shilling",
			},
		},
		{
			name: "Given SRD code and return currency",
			code: "SRD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "968",
				Code:        "SRD",
				Description: "Surinamese dollar",
			},
		},
		{
			name: "Given SSP code and return currency",
			code: "SSP",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "728",
				Code:        "SSP",
				Description: "South Sudanese pound",
			},
		},
		{
			name: "Given STN code and return currency",
			code: "STN",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "930",
				Code:        "STN",
				Description: "São Tomé and Príncipe dobra",
			},
		},
		{
			name: "Given SVC code and return currency",
			code: "SVC",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "222",
				Code:        "SVC",
				Description: "Salvadoran colón",
			},
		},
		{
			name: "Given SYP code and return currency",
			code: "SYP",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "760",
				Code:        "SYP",
				Description: "Syrian pound",
			},
		},
		{
			name: "Given SZL code and return currency",
			code: "SZL",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "748",
				Code:        "SZL",
				Description: "Swazi lilangeni",
			},
		},
		{
			name: "Given THB code and return currency",
			code: "THB",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "764",
				Code:        "THB",
				Description: "Thai baht",
			},
		},
		{
			name: "Given TJS code and return currency",
			code: "TJS",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "972",
				Code:        "TJS",
				Description: "Tajikistani somoni",
			},
		},
		{
			name: "Given TMT code and return currency",
			code: "TMT",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "934",
				Code:        "TMT",
				Description: "Turkmenistan manat",
			},
		},
		{
			name: "Given TND code and return currency",
			code: "TND",
			want: currency.Currency{
				Decimals:    3,
				Factor:      1000,
				Num:         "788",
				Code:        "TND",
				Description: "Tunisian dinar",
			},
		},
		{
			name: "Given TOP code and return currency",
			code: "TOP",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "776",
				Code:        "TOP",
				Description: "Tongan paʻanga",
			},
		},
		{
			name: "Given TRY code and return currency",
			code: "TRY",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "949",
				Code:        "TRY",
				Description: "Turkish lira",
			},
		},
		{
			name: "Given TTD code and return currency",
			code: "TTD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "780",
				Code:        "TTD",
				Description: "Trinidad and Tobago dollar",
			},
		},
		{
			name: "Given TWD code and return currency",
			code: "TWD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "901",
				Code:        "TWD",
				Description: "New Taiwan dollar",
			},
		},
		{
			name: "Given TZS code and return currency",
			code: "TZS",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "834",
				Code:        "TZS",
				Description: "Tanzanian shilling",
			},
		},
		{
			name: "Given UAH code and return currency",
			code: "UAH",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "980",
				Code:        "UAH",
				Description: "Ukrainian hryvnia",
			},
		},
		{
			name: "Given UGX code and return currency",
			code: "UGX",
			want: currency.Currency{
				Decimals:    0,
				Factor:      1,
				Num:         "800",
				Code:        "UGX",
				Description: "Ugandan shilling",
			},
		},
		{
			name: "Given USD code and return currency",
			code: "USD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "840",
				Code:        "USD",
				Description: "United States dollar",
			},
		},
		{
			name: "Given USN code and return currency",
			code: "USN",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "997",
				Code:        "USN",
				Description: "United States dollar (next day) (funds code)",
			},
		},
		{
			name: "Given UYI code and return currency",
			code: "UYI",
			want: currency.Currency{
				Decimals:    0,
				Factor:      1,
				Num:         "940",
				Code:        "UYI",
				Description: "Uruguay Peso en Unidades Indexadas",
			},
		},
		{
			name: "Given UYU code and return currency",
			code: "UYU",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "858",
				Code:        "UYU",
				Description: "Uruguayan peso",
			},
		},
		{
			name: "Given UYW code and return currency",
			code: "UYW",
			want: currency.Currency{
				Decimals:    4,
				Factor:      10000,
				Num:         "927",
				Code:        "UYW",
				Description: "Unidad previsional",
			},
		},
		{
			name: "Given UZS code and return currency",
			code: "UZS",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "860",
				Code:        "UZS",
				Description: "Uzbekistan sum",
			},
		},
		{
			name: "Given VED code and return currency",
			code: "VED",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "926",
				Code:        "VED",
				Description: "Venezuelan digital bolívar",
			},
		},
		{
			name: "Given VES code and return currency",
			code: "VES",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "928",
				Code:        "VES",
				Description: "Venezuelan sovereign bolívar",
			},
		},
		{
			name: "Given VND code and return currency",
			code: "VND",
			want: currency.Currency{
				Decimals:    0,
				Factor:      1,
				Num:         "704",
				Code:        "VND",
				Description: "Vietnamese đồng",
			},
		},
		{
			name: "Given VUV code and return currency",
			code: "VUV",
			want: currency.Currency{
				Decimals:    0,
				Factor:      1,
				Num:         "548",
				Code:        "VUV",
				Description: "Vanuatu vatu",
			},
		},
		{
			name: "Given WST code and return currency",
			code: "WST",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "882",
				Code:        "WST",
				Description: "Samoan tala",
			},
		},
		{
			name: "Given XCD code and return currency",
			code: "XCD",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "951",
				Code:        "XCD",
				Description: "East Caribbean dollar",
			},
		},
		{
			name: "Given XOF code and return currency",
			code: "XOF",
			want: currency.Currency{
				Decimals:    0,
				Factor:      1,
				Num:         "952",
				Code:        "XOF",
				Description: "West African CFA franc",
			},
		},
		{
			name: "Given YER code and return currency",
			code: "YER",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "886",
				Code:        "YER",
				Description: "Yemeni rial",
			},
		},
		{
			name: "Given ZAR code and return currency",
			code: "ZAR",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "710",
				Code:        "ZAR",
				Description: "South African rand",
			},
		},
		{
			name: "Given ZMW code and return currency",
			code: "ZMW",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "967",
				Code:        "ZMW",
				Description: "Zambian kwacha",
			},
		},
		{
			name: "Given ZWL code and return currency",
			code: "ZWL",
			want: currency.Currency{
				Decimals:    2,
				Factor:      100,
				Num:         "932",
				Code:        "ZWL",
				Description: "Zimbabwean dollar",
			},
		},
	}

	for i := 0; i < len(tt); i++ {
		tc := tt[i]

		t.Run(tc.name, func(t *testing.T) {
			// Act
			got, err := currency.GetCurrency(tc.code)

			// Assert
			require.Equal(t, tc.want, got)
			require.NoError(t, err)
		})
	}
}

func TestParseAmountFromDecimalToMinorUnits(t *testing.T) {
	type arguments struct {
		currencyCode string
		amount       decimal.Decimal
	}

	type wantArguments struct {
		wantErr bool
		amount  int64
		err     string
	}

	tt := []struct {
		name string
		args arguments
		want wantArguments
	}{
		{
			name: "Given 'BRL' as currency code and 125.87 as amount then we must to return 12587",
			args: arguments{
				currencyCode: "BRL",
				amount:       decimal.NewFromFloat(125.87),
			},
			want: wantArguments{
				amount: 12587,
			},
		},
		{
			name: "Given 'BIF' as currency code and 125.00 as amount then we must to return 125",
			args: arguments{
				currencyCode: "BIF",
				amount:       decimal.NewFromFloat(125.00),
			},
			want: wantArguments{
				amount: 125,
			},
		},
		{
			name: "Given 'IQD' as currency code and 125.870 as amount then we must to return 125870",
			args: arguments{
				currencyCode: "IQD",
				amount:       decimal.NewFromFloat(125.870),
			},
			want: wantArguments{
				amount: 125870,
			},
		},
		{
			name: "Given 'UYW' as currency code and 125.8701 as amount then we must to return 1258701",
			args: arguments{
				currencyCode: "UYW",
				amount:       decimal.NewFromFloat(125.8701),
			},
			want: wantArguments{
				amount: 1258701,
			},
		},
		{
			name: "Given 'UNKNWON' as currency code and 125.8701 as amount then we must to return error",
			args: arguments{
				currencyCode: "UNKNWON",
				amount:       decimal.NewFromFloat(125.8701),
			},
			want: wantArguments{
				wantErr: true,
				err:     "invalid currency: UNKNWON",
			},
		},
	}

	for i := 0; i < len(tt); i++ {
		tc := tt[i]

		t.Run(tc.name, func(t *testing.T) {
			// Act
			got, err := currency.ParseAmountFromDecimalToMinorUnits(tc.args.amount, tc.args.currencyCode)

			// Assert
			if tc.want.wantErr {
				require.EqualError(t, err, tc.want.err)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want.amount, got)
			}

		})
	}
}

func TestParseAmountFromMinorUnitsToDecimal(t *testing.T) {
	type arguments struct {
		currencyCode string
		amount       int64
	}

	type wantArguments struct {
		wantErr bool
		amount  decimal.Decimal
		err     string
	}

	tt := []struct {
		name string
		args arguments
		want wantArguments
	}{
		{
			name: "Given 'BRL' as currency code and 12587 as amount then we must to return 125.87",
			args: arguments{
				currencyCode: "BRL",
				amount:       12587,
			},
			want: wantArguments{
				amount: decimal.New(12587, -2),
			},
		},
		{
			name: "Given 'BIF' as currency code and 12587 as amount then we must to return 12587",
			args: arguments{
				currencyCode: "BIF",
				amount:       12587,
			},
			want: wantArguments{
				amount: decimal.New(12587, 0),
			},
		},
		{
			name: "Given 'IQD' as currency code and 12587 as amount then we must to return 12.587",
			args: arguments{
				currencyCode: "IQD",
				amount:       12587,
			},
			want: wantArguments{
				amount: decimal.New(12587, -3),
			},
		},
		{
			name: "Given 'UYW' as currency code and 12587 as amount then we must to return 1.2587",
			args: arguments{
				currencyCode: "UYW",
				amount:       12587,
			},
			want: wantArguments{
				amount: decimal.New(12587, -4),
			},
		},
		{
			name: "Given 'UNKNOWN' as currency code and 12587 as amount then we must to return error",
			args: arguments{
				currencyCode: "UNKNOWN",
				amount:       12587,
			},
			want: wantArguments{
				wantErr: true,
				err:     "invalid currency: UNKNOWN",
			},
		},
	}

	for i := 0; i < len(tt); i++ {
		tc := tt[i]

		t.Run(tc.name, func(t *testing.T) {
			// Act
			got, err := currency.ParseAmountFromMinorUnitsToDecimal(tc.args.amount, tc.args.currencyCode)

			// Assert
			if tc.want.wantErr {
				require.EqualError(t, err, tc.want.err)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want.amount.String(), got.String())
			}
		})
	}
}
