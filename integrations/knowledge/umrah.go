// Package knowledge provides a curated knowledge base for Umrah topics.
// Integration Layer — guarantees factually correct context for the LLM.
// Supports dynamic updates via the Telegram /learn command.
package knowledge

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Entry holds curated facts for a specific Umrah topic.
type Entry struct {
	Topic string `json:"topic"`
	Facts string `json:"facts"` // Plain-text facts ready to inject into LLM prompt
}

type kbEntry struct {
	Triggers []string `json:"triggers"`
	Entry    Entry    `json:"entry"`
}

var (
	kbFile = "data/knowledge.json"
	mu     sync.RWMutex
	index  []kbEntry
)

func init() {
	// For local development, if /app/data doesn't exist, we use ./data
	if _, err := os.Stat("/app/data"); err == nil {
		kbFile = "/app/data/knowledge.json"
	}
	
	if err := os.MkdirAll(filepath.Dir(kbFile), 0755); err != nil {
		log.Printf("knowledge: failed to create data dir: %v", err)
	}

	load()
}

// load reads the KB from disk, or seeds it with defaults if missing.
func load() {
	mu.Lock()
	defer mu.Unlock()

	data, err := os.ReadFile(kbFile)
	if err == nil {
		if err := json.Unmarshal(data, &index); err == nil {
			log.Printf("knowledge: loaded %d entries from %s", len(index), kbFile)
			return
		}
		log.Printf("knowledge: failed to parse %s, using defaults: %v", kbFile, err)
	}

	// Seed defaults
	index = defaultIndex
	saveLocked()
}

// saveLocked writes the KB to disk (must be called with mu.Lock held).
func saveLocked() {
	data, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		log.Printf("knowledge: failed to encode kb: %v", err)
		return
	}
	if err := os.WriteFile(kbFile, data, 0644); err != nil {
		log.Printf("knowledge: failed to save kb: %v", err)
	}
}

// Lookup finds the best matching knowledge entry for a given query.
// Returns (facts, true) if found, ("", false) if no match.
func Lookup(query string) (string, bool) {
	mu.RLock()
	defer mu.RUnlock()

	q := strings.ToLower(query)
	for _, kw := range index {
		for _, trigger := range kw.Triggers {
			if strings.Contains(q, trigger) {
				return kw.Entry.Facts, true
			}
		}
	}
	return "", false
}

// Learn adds a new entry to the knowledge base and persists it.
func Learn(topic, triggersComma, facts string) error {
	mu.Lock()
	defer mu.Unlock()

	// Parse triggers
	var triggers []string
	for _, t := range strings.Split(triggersComma, ",") {
		t = strings.TrimSpace(strings.ToLower(t))
		if t != "" {
			triggers = append(triggers, t)
		}
	}

	if len(triggers) == 0 {
		return fmt.Errorf("minimal 1 trigger dibutuhkan")
	}

	// Add or update
	entryFound := false
	for i, kw := range index {
		if strings.EqualFold(kw.Entry.Topic, topic) {
			// Update existing
			index[i].Triggers = append(index[i].Triggers, triggers...)
			// Deduplicate triggers
			seen := make(map[string]bool)
			var uniq []string
			for _, t := range index[i].Triggers {
				if !seen[t] {
					seen[t] = true
					uniq = append(uniq, t)
				}
			}
			index[i].Triggers = uniq
			index[i].Entry.Facts = facts
			entryFound = true
			break
		}
	}

	if !entryFound {
		index = append(index, kbEntry{
			Triggers: triggers,
			Entry: Entry{
				Topic: topic,
				Facts: facts,
			},
		})
	}

	saveLocked()
	return nil
}

// defaultIndex is the initial seeded curated knowledge base.
var defaultIndex = []kbEntry{
	{
		Triggers: []string{"gerbang", "gate", "pintu masuk", "pintu masjidil"},
		Entry: Entry{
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
		Triggers: []string{"tawaf", "mengelilingi kabah", "keliling ka'bah"},
		Entry: Entry{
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
		Triggers: []string{"sai", "sa'i", "safa marwah", "bukit safa"},
		Entry: Entry{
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
		Triggers: []string{"ihram", "niat ihram", "miqat", "miqot", "mikat", "pakaian ihram"},
		Entry: Entry{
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
		Triggers: []string{"masjidil haram", "masjid haram", "masjid makkah"},
		Entry: Entry{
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
