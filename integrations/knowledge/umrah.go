// Package knowledge provides a curated static knowledge base for Umrah topics.
// Integration Layer — guarantees factually correct context for the LLM.
// Used as the primary source before Wikipedia/web search.
package knowledge

import "strings"

// Entry holds curated facts for a specific Umrah topic.
type Entry struct {
	Topic string
	Facts string // Plain-text facts ready to inject into LLM prompt
}

// Lookup finds the best matching knowledge entry for a given query.
// Returns (facts, true) if found, ("", false) if no match.
func Lookup(query string) (string, bool) {
	q := strings.ToLower(query)
	for _, kw := range index {
		for _, trigger := range kw.triggers {
			if strings.Contains(q, trigger) {
				return kw.entry.Facts, true
			}
		}
	}
	return "", false
}

type kbEntry struct {
	triggers []string
	entry    Entry
}

// index is the curated knowledge base.
// Facts are sourced from: Wikipedia, Kemenag RI, official Saudi guides.
var index = []kbEntry{
	{
		triggers: []string{"gerbang", "gate", "pintu masuk", "pintu masjidil"},
		entry: Entry{
			Topic: "Gerbang Masjidil Haram",
			Facts: `Gerbang-gerbang utama Masjidil Haram, Makkah (setelah perluasan terakhir):

SISI BARAT (arah Ajyad):
• Bab al-Malik Abdulaziz (Pintu Raja Abdulaziz) — gerbang utama dan terbesar, 4 menara, akses langsung Ka'bah
• Bab al-Malik Fahd (Pintu Raja Fahd) — gerbang modern besar, 6 escalator, kapasitas tinggi
• Bab al-Umrah (Pintu Umrah) — sisi barat laut, banyak digunakan jamaah yang dari hotel Hilton
• Bab Ajyad — sisi selatan-barat

SISI TIMUR (arah Safa-Marwah):
• Bab as-Safa (Pintu Safa) — dekat bukit Safa, titik awal Sa'i, sering ramai
• Bab al-Marwah (Pintu Marwah) — dekat ujung jalur Sa'i
• Bab Ali — sisi timur laut

SISI UTARA:
• Bab as-Salam (Pintu Keselamatan) — salah satu pintu tertua, bersejarah, digunakan Rasulullah SAW
• Bab al-Malik Abdullah — penambahan terbaru, sisi utara-barat

SISI SELATAN:
• Bab Ibrahim (Pintu Ibrahim) — menghadap Maqam Ibrahim
• Bab al-Wida (Pintu Perpisahan) — biasa digunakan jamaah saat tawaf wada'

Total: Masjidil Haram memiliki 95 pintu setelah ekspansi Saudi Arabia (2015).
Gerbang terbesar: Bab al-Malik Abdulaziz dengan tinggi 23 meter.
Penomoran: Gerbang dinomori untuk memudahkan navigasi, tertera di peta official.`,
		},
	},
	{
		triggers: []string{"tawaf", "mengelilingi kabah", "keliling ka'bah"},
		entry: Entry{
			Topic: "Tawaf",
			Facts: `Tawaf adalah ibadah mengelilingi Ka'bah sebanyak 7 putaran berlawanan arah jarum jam.

Tata cara:
• Dimulai dan diakhiri di garis lurus Hajar Aswad (ditandai lampu hijau di lantai)
• Ka'bah selalu di sebelah kiri jamaah
• Putaran pertama: sunnah berlari-lari kecil (raml) bagi laki-laki untuk 3 putaran pertama
• Setiap sampai di Hajar Aswad: menghadap, mengangkat tangan, atau mencium/menyentuh jika memungkinkan
• Setelah 7 putaran: sholat 2 rakaat di belakang Maqam Ibrahim

Hajar Aswad: batu hitam di sudut tenggara Ka'bah, setinggi 1,5 meter dari lantai.
Multazam: dinding Ka'bah antara Hajar Aswad dan pintu Ka'bah — tempat mustajab berdoa.
Hijir Ismail: area semi-lingkaran di sisi utara Ka'bah, bagian dari bangunan Ka'bah asli.`,
		},
	},
	{
		triggers: []string{"sai", "sa'i", "safa marwah", "bukit safa"},
		entry: Entry{
			Topic: "Sa'i Safa-Marwah",
			Facts: `Sa'i adalah berjalan/berlari 7 kali antara bukit Safa dan Marwah.

Tata cara:
• Dimulai dari bukit Safa (sisi timur Masjidil Haram)
• Berakhir di bukit Marwah (1 perjalanan = 1 hitungan)
• 7 hitungan total (Safa→Marwah = 1, Marwah→Safa = 2, dst)
• Antara lampu hijau (di lorong Sa'i): sunnah berlari bagi laki-laki
• Total jarak: sekitar 450 meter per perjalanan × 7 = ±3,15 km

Waktu: dilakukan setelah Tawaf Qudum (saat Haji) atau Tawaf Umrah.
Mas'a (area Sa'i) sudah dilengkapi AC dan lantai marmer.`,
		},
	},
	{
		triggers: []string{"ihram", "niat ihram", "miqat", "pakaian ihram"},
		entry: Entry{
			Topic: "Ihram & Miqat",
			Facts: `Ihram adalah kondisi suci sebelum melakukan Umrah/Haji, dimulai dari Miqat.

Miqat untuk jamaah Indonesia:
• Dari udara: Yalamlam (biasanya dilewati saat penerbangan, diumumkan pilot)
• Dari Madinah: Dzulhulaifah (Bir Ali) — 9 km dari Masjid Nabawi
• Dari Jeddah langsung: bisa berniat di bandara atau di Masjid Ji'ranah

Pakaian Ihram Pria:
• 2 lembar kain putih tanpa jahitan (rida + izar)
• Tidak boleh menutup kepala, tidak boleh memakai pakaian berjahit
• Sandal: boleh, tapi tidak boleh menutup mata kaki

Pakaian Ihram Wanita:
• Pakaian muslimah biasa (berjahit boleh), menutup aurat sempurna
• Wajah dan telapak tangan tetap terbuka (tidak boleh memakai cadar/sarung tangan)

Larangan selama Ihram: memotong kuku/rambut, memakai wangi-wangian, menikah, berburu.`,
		},
	},
	{
		triggers: []string{"masjidil haram", "masjid haram", "masjid makkah"},
		entry: Entry{
			Topic: "Masjidil Haram",
			Facts: `Masjidil Haram adalah masjid terbesar di dunia, berlokasi di pusat kota Makkah.

Data penting:
• Luas: 356.800 m² (setelah ekspansi 2015)
• Kapasitas: 2,5 juta jamaah (saat musim haji bisa lebih dari 4 juta)
• Di dalam: Ka'bah, Hajar Aswad, Maqam Ibrahim, Hijir Ismail, Sumur Zamzam, Safa-Marwah
• Menara: 9 menara, tertinggi 89 meter
• Jam: Jam Makkah (Abraj Al-Bait) di sebelah masjid, setinggi 601 meter

Waktu terbaik ibadah:
• Tawaf paling nyaman: malam hari (pukul 22.00-04.00 ASA) — lebih sepi
• Sholat subuh di Masjidil Haram pahalanya setara 100.000 sholat
• Lantai tawaf: granit putih yang dingin saat malam, panas saat siang`,
		},
	},
}
