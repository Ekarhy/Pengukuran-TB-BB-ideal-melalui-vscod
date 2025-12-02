package main

// ===================================
//        TIPE DATA LENGKAP
// ===================================

type User struct {
    Nama   string
    Umur   int
    Berat  float64
    Tinggi float64
}

type Request struct {
    Data User
}

type Response struct {
    Body string
}

type Handler interface {
    Execute(Request) Response
}

type BMIHandler struct{}

// ===================================
//              ROUTER
// ===================================

type Router struct {
    routes map[string]Handler
}

func NewRouter() *Router {
    return &Router{
        routes: make(map[string]Handler),
    }
}

func (r *Router) AddRoute(name string, h Handler) {
    r.routes[name] = h
}

func (r *Router) Run(name string, req Request) Response {
    return r.routes[name].Execute(req)
}

// ===================================
//     LOGIKA BMI TANPA LIBRARY
// ===================================

func hitungBMI(berat, tinggi float64) float64 {
    return berat / (tinggi * tinggi)
}

// Konversi int → string tanpa library
func intToString(n int) string {
    if n == 0 {
        return "0"
    }

    digits := []rune{}
    for n > 0 {
        mod := n % 10
        digits = append(digits, rune(mod+'0'))
        n /= 10
    }

    // Reverse
    result := ""
    for i := len(digits) - 1; i >= 0; i-- {
        result += string(digits[i])
    }

    return result
}

// Konversi float → string manual (1 angka desimal)
func floatToString(f float64) string {
    intPart := int(f)
    decimal := int((f - float64(intPart)) * 10)

    return intToString(intPart) + "." + intToString(decimal)
}

// ===================================
//        HANDLER UTAMA
// ===================================

func (h BMIHandler) Execute(req Request) Response {

    user := req.Data
    bmi := hitungBMI(user.Berat, user.Tinggi)

    status := ""
    ideal := false

    if bmi < 18.5 {
        status = "Kurus"
    } else if bmi <= 24.9 {
        status = "Normal"
        ideal = true
    } else if bmi <= 29.9 {
        status = "Gemuk"
    } else {
        status = "Obesitas"
    }

    // SLICE
    kategoriSlice := []string{"Kurus", "Normal", "Gemuk", "Obesitas"}

    // MAP
    kategoriMap := map[string]string{
        "Kurus":    "Tidak Ideal",
        "Normal":   "Ideal",
        "Gemuk":    "Tidak Ideal",
        "Obesitas": "Tidak Ideal",
    }

    // LOOP
    daftarKategori := ""
    for _, v := range kategoriSlice {
        daftarKategori += "- " + v + "\n"
    }

    // SWITCH
    rekomendasi := ""
    switch status {
    case "Kurus":
        rekomendasi = "Perbanyak makan bergizi."
    case "Normal":
        rekomendasi = "Pertahankan pola hidup sehat."
    case "Gemuk":
        rekomendasi = "Kurangi makanan berlemak."
    default:
        rekomendasi = "Olahraga rutin dan diet sehat."
    }

    output :=
        "=== APLIKASI BMI ===\n" +
            "Nama: " + user.Nama + "\n" +
            "Umur: " + intToString(user.Umur) + "\n" +
            "Berat: " + floatToString(user.Berat) + "\n" +
            "Tinggi: " + floatToString(user.Tinggi) + "\n" +
            "BMI Anda: " + floatToString(bmi) + "\n" +
            "Status: " + status + "\n" +
            "Ideal: "

    if ideal {
        output += "Ya\n"
    } else {
        output += "Tidak\n"
    }

    output +=
        "Rekomendasi: " + rekomendasi + "\n\n" +
            "Daftar kategori (loop):\n" + daftarKategori +
            "\nStatus menurut map: " + kategoriMap[status] + "\n"

    return Response{Body: output}
}

// ===================================
//                MAIN
// ===================================

func main() {

    router := NewRouter()
    router.AddRoute("BMI", BMIHandler{})

    user := User{
        Nama:   "Eka",
        Umur:   20,
        Berat:  65.0,
        Tinggi: 1.70,
    }

    req := Request{Data: user}

    res := router.Run("BMI", req)

    print(res.Body)
}
