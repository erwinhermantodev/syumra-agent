// Package knowledge provides a curated knowledge base for Umrah topics.
// Integration Layer — guarantees factually correct context for the LLM.
// Supports dynamic updates via the Telegram /learn command.
// Backed by MongoDB for scalable storage and Text Indexing.
package knowledge

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Document represents a knowledge entry in MongoDB.
type Document struct {
	Topic    string   `bson:"topic"`
	Facts    string   `bson:"facts"`
	Triggers []string `bson:"triggers"`
}

// Entry and kbEntry are kept for backward compatibility with the massive defaultIndex.
type Entry struct {
	Topic string
	Facts string
}

type kbEntry struct {
	Triggers []string
	Entry    Entry
}

var (
	client     *mongo.Client
	collection *mongo.Collection
)

func init() {
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		uri = "mongodb://localhost:27017"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var err error
	client, err = mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		log.Printf("knowledge: failed to connect to mongo: %v", err)
		return
	}

	// Verify connection
	if err := client.Ping(ctx, nil); err != nil {
		log.Printf("knowledge: mongo ping failed: %v", err)
		return
	}

	collection = client.Database("syumra").Collection("knowledge")

	// Create Text Index on triggers and topic
	indexModel := mongo.IndexModel{
		Keys: bson.D{
			{Key: "topic", Value: "text"},
			{Key: "triggers", Value: "text"},
		},
		Options: options.Index().SetWeights(bson.M{
			"topic":    2,
			"triggers": 10, // Triggers have highest weight
		}),
	}
	_, err = collection.Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		log.Printf("knowledge: failed to create text index: %v", err)
	}

	// Seed defaults if empty
	count, err := collection.CountDocuments(ctx, bson.M{})
	if err == nil && count == 0 {
		var docs []interface{}
		for _, kw := range defaultIndex {
			docs = append(docs, Document{
				Topic:    kw.Entry.Topic,
				Facts:    kw.Entry.Facts,
				Triggers: kw.Triggers,
			})
		}
		_, err = collection.InsertMany(ctx, docs)
		if err != nil {
			log.Printf("knowledge: failed to seed defaults: %v", err)
		} else {
			log.Printf("knowledge: seeded %d default entries into MongoDB", len(docs))
		}
	} else if err == nil {
		log.Printf("knowledge: connected to MongoDB, found %d entries", count)
	}
}

// Lookup finds the best matching knowledge entry for a given query using Text Search.
// It fetches top matches from MongoDB, then does a deterministic substring check
// to prevent keyword-stuffing false positives from raw textScore.
func Lookup(query string) (string, bool) {
	if collection == nil {
		return "", false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 1. Text search to narrow down candidates
	filter := bson.M{"$text": bson.M{"$search": query}}
	opts := options.Find().
		SetSort(bson.M{"score": bson.M{"$meta": "textScore"}}).
		SetLimit(10)

	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		if err != mongo.ErrNoDocuments {
			log.Printf("knowledge: lookup error: %v", err)
		}
		return "", false
	}
	defer cursor.Close(ctx)

	var docs []Document
	if err := cursor.All(ctx, &docs); err != nil {
		return "", false
	}
	if len(docs) == 0 {
		return "", false
	}

	// 2. Find the best exact match based on length of matched trigger
	//    This prevents "restoran makkah" from outscoring a direct "restoran" match.
	bestMatchLen := -1
	var bestFacts string
	qLower := strings.ToLower(query)

	for _, doc := range docs {
		// Check topic name itself
		topicLower := strings.ToLower(doc.Topic)
		if strings.Contains(qLower, topicLower) || strings.Contains(topicLower, qLower) {
			if len(topicLower) > bestMatchLen {
				bestMatchLen = len(topicLower)
				bestFacts = doc.Facts
			}
		}

		// Check triggers
		for _, trigger := range doc.Triggers {
			t := strings.ToLower(trigger)
			if strings.Contains(qLower, t) {
				if len(t) > bestMatchLen {
					bestMatchLen = len(t)
					bestFacts = doc.Facts
				}
			}
		}
	}

	// If we found a deterministic substring match, return it
	if bestMatchLen > -1 {
		return bestFacts, true
	}

	// 3. Fallback to the highest textScore document
	return docs[0].Facts, true
}

// Learn adds a new entry to the knowledge base or updates an existing one.
func Learn(topic, triggersComma, facts string) error {
	if collection == nil {
		return fmt.Errorf("database not connected")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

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

	filter := bson.M{"topic": topic}
	update := bson.M{
		"$set": bson.M{
			"facts": facts,
		},
		"$addToSet": bson.M{
			"triggers": bson.M{"$each": triggers},
		},
	}
	opts := options.Update().SetUpsert(true)

	_, err := collection.UpdateOne(ctx, filter, update, opts)
	return err
}

// defaultIndex is the initial seeded curated knowledge base.
var defaultIndex = []kbEntry{

	// =========================================================
	// UMRAH — RUKUN, WAJIB, TATA CARA
	// =========================================================
	{
		Triggers: []string{"rukun umrah", "syarat umrah", "wajib umrah", "tata cara umrah", "urutan umrah", "langkah umrah", "cara umrah"},
		Entry: Entry{
			Topic: "Rukun & Wajib Umrah",
			Facts: `RUKUN UMRAH (jika ditinggalkan, umrah tidak sah):
1. Ihram — niat masuk ihram dari miqat
2. Tawaf — mengelilingi Ka'bah 7 putaran
3. Sa'i — berjalan antara Safa dan Marwah 7 kali
4. Tahallul — mencukur/memotong rambut (minimal 3 helai)
5. Tertib — dilaksanakan secara berurutan

WAJIB UMRAH (jika ditinggalkan, wajib membayar dam/denda):
1. Berihram dari miqat yang telah ditentukan
2. Menjauhi larangan ihram selama dalam kondisi ihram

URUTAN PELAKSANAAN UMRAH:
1. Mandi & memakai pakaian ihram sebelum miqat
2. Shalat sunnah ihram 2 rakaat (jika memungkinkan)
3. Niat ihram Umrah di miqat: "Labbaikallahumma Umrah"
4. Membaca talbiyah terus-menerus hingga melihat Ka'bah
5. Memasuki Masjidil Haram — dahulukan kaki kanan
6. Tawaf 7 putaran (dimulai dari Hajar Aswad, Ka'bah di kiri)
7. Shalat 2 rakaat di belakang Maqam Ibrahim
8. Minum air Zamzam, doa di Multazam
9. Sa'i 7 kali antara Safa dan Marwah
10. Tahallul (cukur/potong rambut) — umrah selesai

LARANGAN SAAT IHRAM:
• Pria: menutup kepala, memakai pakaian berjahit, memakai sepatu yang menutup mata kaki
• Wanita: menutup wajah (cadar) dan telapak tangan (sarung tangan)
• Semua: memakai wangi-wangian, memotong kuku/rambut, berburu binatang darat, menikah/melamar, bersetubuh, mencabut tanaman di tanah haram`,
		},
	},
	{
		Triggers: []string{"tahallul", "cukur rambut", "potong rambut", "gundul umrah", "halq", "taqsir"},
		Entry: Entry{
			Topic: "Tahallul (Cukur Rambut)",
			Facts: `Tahallul adalah mencukur atau memotong rambut sebagai penutup ibadah Umrah/Haji.

Dua jenis tahallul:
• Halq: mencukur habis seluruh rambut kepala — lebih utama bagi laki-laki
• Taqsir: memotong sebagian rambut (minimal 3 helai dari setiap sisi) — boleh untuk laki-laki, wajib untuk perempuan

Ketentuan:
• Dilakukan setelah Sa'i selesai
• Bagi wanita: cukup memotong ujung rambut sepanjang ruas jari (sekitar 2,5 cm), tidak perlu gundul
• Setelah tahallul, semua larangan ihram GUGUR — jamaah boleh kembali berpakaian biasa, memakai wangi-wangian, dll.
• Tempat tahallul: bisa di dalam atau di luar Masjidil Haram; banyak tukang cukur (muhaliq) tersedia di sekitar Masjidil Haram dan hotel-hotel
• Biaya cukur di Makkah: biasanya SAR 5–20 (nego)

Doa setelah tahallul:
"Allahummaghfir lil muhaliqin warhamhum waghfir lil muqassirin"
(Ya Allah ampunilah orang-orang yang mencukur dan yang memotong rambutnya)`,
		},
	},
	{
		Triggers: []string{"talbiyah", "lafaz talbiyah", "bacaan talbiyah", "labbaik"},
		Entry: Entry{
			Topic: "Talbiyah",
			Facts: `Talbiyah adalah bacaan wajib sejak niat ihram hingga memulai Tawaf.

Lafaz Talbiyah:
"Labbaikallahumma labbaik, labbaika laa syariika laka labbaik.
Innal hamda wan ni'mata laka wal mulk, laa syariika lak."

Artinya:
"Aku datang memenuhi panggilan-Mu ya Allah, aku datang memenuhi panggilan-Mu.
Aku datang memenuhi panggilan-Mu, tiada sekutu bagi-Mu, aku datang.
Sesungguhnya segala puji, nikmat, dan kerajaan adalah milik-Mu, tiada sekutu bagi-Mu."

Ketentuan:
• Dibaca berulang-ulang sejak niat ihram di miqat
• Dibaca nyaring bagi laki-laki, lirih bagi perempuan
• Dihentikan saat mulai Tawaf (saat melihat Ka'bah dan hendak memulai Tawaf)
• Dianjurkan dibaca saat naik kendaraan, turun kendaraan, naik bukit, dan setiap bertemu orang`,
		},
	},
	{
		Triggers: []string{"doa umrah", "doa tawaf", "doa sai", "doa masuk masjid", "doa melihat kabah", "doa zamzam", "doa ihram"},
		Entry: Entry{
			Topic: "Doa-Doa Penting Umrah",
			Facts: `DOA MASUK MASJIDIL HARAM:
"Bismillah, Allahumma shalli 'ala Muhammad. Allahumma ighfirli wa iftahli abwaaba rahmatik."
(Dengan nama Allah, ya Allah limpahkan shalawat atas Muhammad. Ya Allah ampuni aku dan buka pintu rahmat-Mu untukku.)

DOA MELIHAT KA'BAH PERTAMA KALI:
Angkat tangan dan berdoa apa saja — ini waktu mustajab. Dianjurkan membaca:
"Allahumma zid hadzal baita tasyriifan wa ta'zhiiman wa takriiman wa mahaabatan, wa zid man syarrafahu wa karramahu mimman hajjahu aw i'tamarahu tasyriifan wa takriiman wa birran."

DOA PUTARAN TAWAF (antara Rukun Yamani dan Hajar Aswad):
"Rabbana aatina fid dunya hasanah, wa fil aakhirati hasanah, wa qina 'adzaaban naar."

DOA DI MULTAZAM:
Berdoa dengan khusyuk — ini salah satu tempat paling mustajab. Tempelkan dada dan pipi ke dinding Ka'bah, angkat tangan.

DOA DI MAQAM IBRAHIM:
"Wattakhidzuu min maqaami ibraahiima mushallaa."
Kemudian shalat 2 rakaat.

DOA NAIK BUKIT SAFA (awal Sa'i):
"Innash-Shafa wal Marwata min sya'aairillah..."
Kemudian menghadap Ka'bah, takbir 3x, berdoa.

DOA MINUM ZAMZAM:
"Allahumma inni as'aluka 'ilman naafi'an wa rizqan waasi'an wa syifaa'an min kulli daa'in."
(Ya Allah aku memohon ilmu yang bermanfaat, rezeki yang luas, dan kesembuhan dari segala penyakit.)
Diminum sambil menghadap kiblat, 3 tegukan, tidak boleh bernafas dalam gelas.`,
		},
	},
	{
		Triggers: []string{"dam", "denda ihram", "fidyah", "denda umrah", "pelanggaran ihram"},
		Entry: Entry{
			Topic: "Dam & Denda Pelanggaran Ihram",
			Facts: `Dam adalah denda/tebusan bagi jamaah yang melanggar ketentuan ihram atau meninggalkan wajib umrah/haji.

JENIS-JENIS DAM:
1. Dam Tartib wa Ta'dil (urutan & takaran):
   • Menyembelih seekor kambing, atau
   • Berpuasa 10 hari (3 di tanah haram, 7 di rumah), atau
   • Memberi makan 6 orang miskin (masing-masing 1 mud = ±750 gram makanan pokok)
   Berlaku untuk: meninggalkan miqat, meninggalkan wajib haji lainnya

2. Dam Fidyah (untuk pelanggaran ihram tertentu):
   • Menyembelih seekor kambing, atau
   • Berpuasa 3 hari, atau
   • Beri makan 6 orang miskin
   Berlaku untuk: mencukur rambut, memotong kuku, memakai wangi-wangian, memakai pakaian berjahit (darurat)

3. Dam Jima' (bersetubuh saat ihram):
   • Menyembelih seekor unta atau sapi
   • Umrah/haji tetap dilanjutkan tapi wajib mengulang dari miqat

PELANGGARAN RINGAN (tanpa dam):
• Memakai jam tangan, kacamata, cincin (tidak permanen) — tidak berdampang dam
• Tidur dan lupa membaca talbiyah — tidak ada dam

Penyembelihan dam dilakukan di Makkah/Mina dan dagingnya untuk fakir miskin setempat.
Bisa dikuasakan melalui lembaga resmi atau bank dam di Makkah (tersedia untuk jamaah).`,
		},
	},

	// =========================================================
	// TAWAF
	// =========================================================
	{
		Triggers: []string{"tawaf", "mengelilingi kabah", "keliling ka'bah", "keliling kabah"},
		Entry: Entry{
			Topic: "Tawaf",
			Facts: `Tawaf adalah ibadah mengelilingi Ka'bah sebanyak 7 putaran berlawanan arah jarum jam.

JENIS-JENIS TAWAF:
• Tawaf Qudum: tawaf selamat datang saat pertama masuk Makkah (sunnah Haji)
• Tawaf Umrah: tawaf wajib dalam ibadah Umrah
• Tawaf Ifadhah: tawaf wajib Haji setelah wukuf Arafah
• Tawaf Wada: tawaf perpisahan sebelum meninggalkan Makkah (wajib bagi jamaah luar Makkah)
• Tawaf Sunnah: tawaf sukarela kapan saja

TATA CARA TAWAF:
1. Dalam kondisi suci (berwudhu), menutup aurat
2. Dimulai tepat di garis lurus Hajar Aswad (ditandai lampu/garis hijau di lantai & dinding)
3. Ka'bah selalu di sebelah KIRI jamaah
4. Menghadap Hajar Aswad: mengangkat tangan dan mengucap "Bismillah, Allahu Akbar" atau mencium/menyentuh jika memungkinkan
5. Sunnah raml (berlari-lari kecil) pada 3 putaran pertama bagi pria — hanya pada Tawaf Qudum dan Tawaf Umrah
6. Idhthiba' (membuka bahu kanan): meletakkan kain ihram di bawah ketiak kanan — hanya saat tawaf bagi pria
7. Saat melewati Rukun Yamani (sudut sebelum Hajar Aswad): usap dengan tangan kanan atau tunjuk tanpa diucapkan "Bismillah Allahu Akbar"
8. Setelah 7 putaran: tutup bahu kanan kembali
9. Shalat 2 rakaat di belakang Maqam Ibrahim (baca Al-Kafirun rakaat 1, Al-Ikhlas rakaat 2)

EMPAT SUDUT KA'BAH:
• Rukun Hajar Aswad (Tenggara) — titik awal tawaf
• Rukun Iraqi (Timur Laut)
• Rukun Syami (Barat Laut)
• Rukun Yamani (Barat Daya) — diusap setiap putaran

LOKASI TAWAF:
• Lantai dasar (mataf): paling dekat Ka'bah, paling ramai
• Lantai 1 & 2: lebih lega, cocok untuk yang sudah tua atau kesulitan berdesak
• Rooftop: tersedia tapi paling jauh
• Jarak Ka'bah ke tepi mataf: ±25 meter

Tips: Tawaf paling nyaman pukul 23.00–04.00 ASA (waktu Arab Saudi). Hindari setelah shalat Jumat dan setelah Subuh karena sangat padat. Gunakan alas kaki atau kaus kaki karena lantai panas di siang hari.`,
		},
	},

	// =========================================================
	// SA'I
	// =========================================================
	{
		Triggers: []string{"sai", "sa'i", "safa marwah", "bukit safa", "bukit marwah", "mas'a", "masy'a"},
		Entry: Entry{
			Topic: "Sa'i Safa-Marwah",
			Facts: `Sa'i adalah berjalan/berlari 7 kali antara bukit Safa dan Marwah, mengenang perjuangan Siti Hajar mencari air untuk Nabi Ismail.

TATA CARA SA'I:
1. Dimulai dari bukit Safa (sisi timur Masjidil Haram, dekat Bab as-Safa)
2. Naiki bukit Safa, menghadap Ka'bah, berdoa (takbir 3x, baca doa)
3. Berjalan menuju Marwah = hitungan ke-1
4. Naiki bukit Marwah, menghadap Ka'bah, berdoa
5. Berjalan kembali ke Safa = hitungan ke-2
6. Ulangi hingga hitungan ke-7 (berakhir di Marwah)
7. Doa penutup Sa'i

ANTARA DUA LAMPU HIJAU:
• Bagi laki-laki: berlari-lari kecil (sunnah)
• Bagi perempuan dan yang lemah: boleh berjalan biasa

DATA TEKNIS:
• Jarak Safa–Marwah: ±450 meter (satu arah)
• Total jarak 7 putaran: ±3,15 km
• Mas'a (area Sa'i) bertingkat 3 dengan AC
• Lantai bawah: bisa untuk kursi roda
• Perjalanan kursi roda bisa dibantu petugas (tersedia gratis/berbayar)

WAKTU PELAKSANAAN:
• Sa'i Umrah: dilakukan setelah Tawaf Umrah
• Sa'i Haji Ifrad/Qiran: setelah Tawaf Qudum
• Sa'i Haji Tamattu: setelah Tawaf Ifadhah

SA'I BOLEH DILAKUKAN:
• Tanpa ihram (jika dilakukan setelah Tawaf Ifadhah yang tertunda)
• Tanpa wudhu (meski sunnah berwudhu)
• Sambil duduk di kursi roda`,
		},
	},

	// =========================================================
	// IHRAM & MIQAT
	// =========================================================
	{
		Triggers: []string{"ihram", "niat ihram", "miqat", "miqot", "mikat", "pakaian ihram", "kain ihram"},
		Entry: Entry{
			Topic: "Ihram & Miqat",
			Facts: `Ihram adalah kondisi suci sebelum melakukan Umrah/Haji, dimulai dari Miqat.

MIQAT MAKANI (titik geografis) UNTUK JAMAAH INDONESIA:
• Dari udara (penerbangan langsung ke Jeddah/Makkah): Yalamlam — pilot/awak akan mengumumkan
• Dari Madinah darat: Dzulhulaifah (Bir Ali) — 9 km dari Masjid Nabawi, ada masjid besar
• Dari arah Syam/Yordania: Al-Juhfah (dekat Rabigh)
• Dari arah Najd/Riyadh: Qarnul Manazil (As-Sail)
• Dari arah Yaman: Yalamlam (85 km selatan Makkah)
• Dari arah Iraq: Dzatu Irqin
• Yang sudah berada di dalam Makkah/Tanah Haram: berniat ihram dari dalam kamar/masjid terdekat

CARA MEMAKAI IHRAM PRIA:
• Mandi sunnah ihram terlebih dahulu
• Kenakan izar (kain bawah) dililitkan setinggi pusar
• Kenakan rida (kain atas) dililitkan di badan
• Tidak boleh menutup kepala (termasuk saat shalat — cukup menghadap kiblat tanpa penutup kepala)
• Sandal: boleh, tapi tidak menutup mata kaki (sandal jepit/sandal Nabi dianjurkan)
• Boleh memakai kacamata, jam tangan, cincin, ikat pinggang tanpa jahitan

CARA MEMAKAI IHRAM WANITA:
• Pakaian muslimah lengkap berjahit boleh (gamis + jilbab)
• Wajah dan telapak tangan HARUS terbuka (tidak boleh cadar/sarung tangan)
• Boleh memakai kaos kaki
• Warna pakaian bebas (tidak harus putih), tapi dianjurkan tidak mencolok
• Boleh memakai parfum sebelum niat ihram, tidak boleh setelah niat

NIAT IHRAM:
• Umrah: "Labbaikallahumma Umrah" atau "Nawaitul Umrata wa ahramtu biha lillahi ta'ala"
• Haji: "Labbaikallahumma Hajjan"
• Haji Tamattu: Umrah dulu → tahallul → ihram haji baru dari Makkah

LARANGAN IHRAM LENGKAP:
1. Mencabut/memotong rambut (termasuk rambut badan)
2. Memotong kuku
3. Memakai wewangian/parfum (termasuk sabun, shampo berbau)
4. Bersetubuh / bercumbu (bahkan bercanda berbau seks)
5. Melamar / menikah / menikahkan
6. Memburu binatang darat
7. Menebang pohon/mencabut tanaman di tanah haram
8. Pria: menutup kepala, memakai pakaian berjahit
9. Wanita: menutup wajah & telapak tangan`,
		},
	},

	// =========================================================
	// KA'BAH & UNSUR-UNSURNYA
	// =========================================================
	{
		Triggers: []string{"ka'bah", "kabah", "baitullah", "rumah allah", "kiblat"},
		Entry: Entry{
			Topic: "Ka'bah",
			Facts: `Ka'bah adalah bangunan suci berbentuk kubus di tengah Masjidil Haram, Makkah. Merupakan kiblat seluruh umat Islam di dunia.

DATA FISIK KA'BAH:
• Bentuk: kubus (bukan sempurna — sedikit trapesium)
• Tinggi: 13,1 meter
• Panjang sisi (Timur-Barat): 11,53 meter
• Panjang sisi (Utara-Selatan): 12,04 meter
• Dibangun dari batu granit biru-abu dari bukit Jabal Abu Qubais
• Kiswah (kain penutup): kain sutra hitam bermotif emas, diganti setiap 9 Dzulhijjah, diproduksi di pabrik khusus di Makkah

BAGIAN-BAGIAN KA'BAH:
• Hajar Aswad: batu hitam di sudut tenggara, ketinggian 1,5 m dari lantai, titik awal tawaf
• Pintu Ka'bah (Bab al-Ka'bah): pintu emas setinggi 3,06 m, hanya dibuka saat acara khusus
• Multazam: dinding antara Hajar Aswad dan pintu Ka'bah, tempat mustajab berdoa
• Mizab ar-Rahmah: talang emas di atas Hijir Ismail untuk mengalirkan air hujan
• Syadzarwan: pondasi/tepi bawah Ka'bah yang menjorok keluar
• Rukun (4 sudut): Hajar Aswad, Iraqi, Syami, Yamani

HIJIR ISMAIL:
• Area semi-lingkaran di sisi utara Ka'bah (sisi Irak/Syam)
• Dilingkari dinding setinggi 1,3 meter (al-Hatim)
• Merupakan bagian dari Ka'bah asli yang dibangun Nabi Ibrahim
• Shalat di dalamnya = shalat di dalam Ka'bah
• Kuburan Nabi Ismail dan Siti Hajar dipercaya ada di sini
• Jamaah wajib mengelilingi Hijir Ismail (tidak boleh memotong lewat dalam) saat Tawaf

MAQAM IBRAHIM:
• Batu tempat Nabi Ibrahim berdiri saat membangun Ka'bah
• Kini tersimpan dalam kotak kaca/emas, terletak ±13 meter dari pintu Ka'bah
• Shalat 2 rakaat di belakangnya setelah Tawaf adalah sunnah muakkad`,
		},
	},
	{
		Triggers: []string{"hajar aswad", "batu hitam", "hajar aswad asal", "mencium hajar aswad"},
		Entry: Entry{
			Topic: "Hajar Aswad",
			Facts: `Hajar Aswad (Batu Hitam) adalah batu suci di sudut tenggara Ka'bah, titik awal dan akhir Tawaf.

FAKTA HAJAR ASWAD:
• Asal: batu dari surga (hadits sahih: "diturunkan dari surga lebih putih dari susu, dosa manusialah yang menjadikannya hitam")
• Warna: coklat-hitam, mengkilap karena jutaan kali disentuh/dicium
• Ukuran: sekitar 30 cm × 20 cm (tersisa; aslinya satu batu utuh)
• Kondisi: pecah menjadi 8 bagian, dikumpulkan dan dirawat dalam bingkai perak oval
• Ketinggian dari lantai: ±1,5 meter
• Posisi: sudut tenggara Ka'bah (Rukun Hajar Aswad)

SEJARAH SINGKAT:
• Awalnya batu putih bersih dari surga yang dibawa Jibril untuk Nabi Ibrahim
• Pernah dicuri kaum Qaramithah (317 H/930 M) selama 22 tahun, kemudian dikembalikan
• Sempat hancur saat kebakaran Ka'bah era Abdullah bin Zubair (64 H), dikumpulkan dan dirawat

CARA ISTILAM (menyentuh/menghadap Hajar Aswad) SAAT TAWAF:
1. Mencium langsung: hanya mungkin bila kondisi sangat sepi (sangat jarang)
2. Menyentuh dengan tangan lalu mencium tangan
3. Menghadap ke arahnya, mengangkat tangan, membaca "Bismillah Allahu Akbar" — ini yang paling umum dilakukan

Tidak perlu memaksakan diri berdesak-desakan hanya untuk mencium Hajar Aswad. Isyarat tangan saat melewatinya sudah sah sebagai istilam.`,
		},
	},
	{
		Triggers: []string{"zamzam", "air zamzam", "sumur zamzam", "minum zamzam"},
		Entry: Entry{
			Topic: "Sumur & Air Zamzam",
			Facts: `Sumur Zamzam adalah sumur bersejarah di dalam Masjidil Haram, air paling berkah di dunia menurut Islam.

LOKASI & DATA TEKNIS:
• Lokasi: ±20 meter sebelah timur Ka'bah (di bawah lantai Masjidil Haram)
• Kedalaman sumur: ±30 meter (kedalaman air dari permukaan ±4 meter)
• Diameter sumur: ±2,66 meter
• Debit air: mampu menghasilkan 18,5 liter/detik
• Sumber: aquifer dalam yang terhubung ke jaringan air bawah tanah pegunungan

SEJARAH:
• Muncul saat Siti Hajar berlari antara Safa-Marwah mencari air untuk bayi Ismail
• Malaikat Jibril menghentakkan sayap/kakinya, muncullah air
• Sumur ini tidak pernah kering sejak ribuan tahun

KHASIAT DAN KEISTIMEWAAN:
• Hadits Nabi: "Air Zamzam itu sesuai dengan niat peminumnya"
• Mengandung bikarbonat, kalsium, magnesium, dll — bersih dan menyehatkan
• Tidak perlu direbus, bisa langsung diminum

CARA MINUM ZAMZAM YANG SUNNAH:
1. Menghadap kiblat
2. Membaca basmalah
3. Minum 3 tegukan tanpa bernafas dalam gelas
4. Berdoa sesuai hajat
5. Dianjurkan menuangkan ke kepala dan badan

DISTRIBUSI ZAMZAM DI MASJIDIL HARAM:
• Dispenser zamzam tersebar di seluruh area masjid (berkode "ZAM")
• Tersedia dalam keadaan dingin dan normal
• Di lantai tawaf, di area Sa'i, di semua lantai
• Jamaah boleh membawa pulang dalam kemasan yang tersedia di toko resmi

LARANGAN:
• Memasukkan tangan ke dalam dispenser
• Membuang-buang air Zamzam
• Di bandara Indonesia: masuk koper bagasi pesawat max 5 liter (beli di sana), bukan dibawa sendiri dari sumur`,
		},
	},
	{
		Triggers: []string{"multazam", "mustajab", "tempat berdoa", "doa dikabulkan"},
		Entry: Entry{
			Topic: "Multazam",
			Facts: `Multazam adalah bagian dinding Ka'bah yang terletak antara Hajar Aswad dan pintu Ka'bah, dianggap sebagai tempat paling mustajab untuk berdoa.

LOKASI TEPAT:
• Dinding Ka'bah sisi tenggara
• Panjang sekitar 2 meter antara Hajar Aswad dan pintu Ka'bah
• Setinggi dada hingga kepala jamaah

CARA BERDOA DI MULTAZAM:
1. Tempelkan dada ke dinding Ka'bah
2. Tempelkan pipi kanan ke dinding
3. Angkat kedua tangan ke atas, genggam bagian dinding
4. Berdoa dengan khusyuk, boleh dalam bahasa apa pun
5. Menangis sangat dianjurkan di sini

WAKTU TERBAIK:
• Setelah selesai Tawaf dan shalat 2 rakaat di Maqam Ibrahim
• Saat kondisi sepi (malam hari setelah Isya atau dini hari)
• Bisa sangat ramai saat musim haji — boleh berdoa dari jarak jauh dengan menghadap ke arahnya

Multazam adalah salah satu dari sekian tempat mustajab di Masjidil Haram. Tempat lain yang mustajab: di dalam Ka'bah, di Hijir Ismail, di Maqam Ibrahim, saat memandang Ka'bah pertama kali, di sumur Zamzam.`,
		},
	},

	// =========================================================
	// MASJIDIL HARAM
	// =========================================================
	{
		Triggers: []string{"masjidil haram", "masjid haram", "masjid makkah", "masjid al haram"},
		Entry: Entry{
			Topic: "Masjidil Haram",
			Facts: `Masjidil Haram adalah masjid terbesar di dunia, berlokasi di pusat kota Makkah, Arab Saudi.

DATA UMUM:
• Luas total: ±356.800 m² (setelah ekspansi 2015, termasuk area luar)
• Luas area terbuka keseluruhan: lebih dari 900.000 m² (termasuk plaza/halaman)
• Kapasitas normal: 2,5 juta jamaah; saat puncak haji: 4+ juta jamaah
• Jumlah pintu: 95 pintu (setelah ekspansi terakhir)
• Jumlah menara: 9 menara, tertinggi 89 meter
• Jam Makkah (Abraj Al-Bait): berdiri di sebelah barat laut Masjidil Haram, setinggi 601 meter

LANTAI-LANTAI MASJIDIL HARAM:
• Lantai Dasar (Mataf): area tawaf di sekitar Ka'bah, lantai granit putih
• Lantai 1: shalat dan tawaf
• Lantai 2: shalat dan tawaf
• Atap (Rooftop): bisa untuk shalat dan tawaf, kapasitas tambahan
• Area bawah tanah: Zamzam, toilet, tempat wudhu

FASILITAS:
• Toilet dan tempat wudhu: di seluruh penjuru masjid dan bawah tanah
• Eskalator: ratusan unit di semua pintu dan antar lantai
• Kursi roda: tersedia di pintu-pintu utama (berbayar SAR 10-50)
• Lift: tersedia khusus difabel dan lansia
• AC: sistem terpusat di seluruh masjid kecuali mataf yang sebagian terbuka
• Petugas (Askar): berseragam putih/cokelat, membantu jamaah di setiap sudut
• Ambulans dan klinik: tersedia 24 jam di beberapa titik

WAKTU TERBAIK BERIBADAH:
• Tawaf & Sa'i paling nyaman: pukul 23.00–04.00 ASA
• Shalat subuh berjamaah di Masjidil Haram: pahala setara 100.000 shalat
• Hindari shalat Jumat — masjid sangat penuh, wajib datang lebih awal
• Waktu paling padat: setelah shalat Ashar dan Maghrib

KEUTAMAAN:
• Satu shalat di Masjidil Haram = 100.000 shalat di masjid lain
• Termasuk dalam tiga masjid yang dianjurkan safar: Masjidil Haram, Masjid Nabawi, Masjidil Aqsha`,
		},
	},
	{
		Triggers: []string{"gerbang", "gate", "pintu masuk", "pintu masjidil", "pintu masjid haram", "pintu kabah"},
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

	// =========================================================
	// MAKKAH — TEMPAT-TEMPAT BERSEJARAH
	// =========================================================
	{
		Triggers: []string{"jabal nur", "gua hira", "hira", "goa hira", "tempat wahyu"},
		Entry: Entry{
			Topic: "Jabal Nur & Gua Hira",
			Facts: `Jabal Nur (Gunung Cahaya) adalah gunung bersejarah di Makkah tempat Nabi Muhammad SAW menerima wahyu pertama.

LOKASI & DATA:
• Jarak dari Masjidil Haram: ±5 km ke arah timur-laut Makkah
• Tinggi gunung: ±642 meter dari permukaan laut
• Jumlah anak tangga menuju puncak: sekitar 1.500 anak tangga
• Waktu tempuh naik: 45–90 menit (tergantung kondisi fisik)
• Gua Hira berada di dekat puncak, sisi kanan

SEJARAH GIPSI GUA HIRA:
• Di sini Nabi Muhammad SAW sering berkhalwat (menyendiri) sebelum menjadi Rasul
• Wahyu pertama (Al-Alaq 1–5) turun di gua ini pada 17 Ramadhan, sekitar tahun 610 M
• Malaikat Jibril mendatangi Nabi dan memeluknya, lalu membacakan "Iqra' bismirabbika..."
• Siti Khadijah mendampingi dan meyakinkan Nabi setelah menerima wahyu pertama

KONDISI GUA HIRA:
• Ukuran: sangat kecil, cukup untuk 4–5 orang
• Dari mulut gua: bisa melihat Ka'bah di bawah jika cuaca cerah
• Kondisi jalan: bebatuan, cukup terjal di beberapa bagian
• Fasilitas: ada beberapa warung dan toilet di kaki gunung

CATATAN PENTING:
• Ulama berbeda pendapat tentang hukum ziarah ke Jabal Nur — mayoritas mengatakan boleh tanpa tujuan ibadah khusus (tidak ada doa/shalat sunnah khusus di sana)
• Disarankan menggunakan alas kaki yang kuat (bukan sandal jepit)
• Tidak disarankan untuk lansia dan yang bermasalah dengan lutut
• Waktu terbaik: pagi hari sebelum panas terik (setelah Subuh atau jam 06.00–09.00)`,
		},
	},
	{
		Triggers: []string{"jabal tsur", "gua tsur", "goa tsur", "jabal tsaur", "hijrah nabi"},
		Entry: Entry{
			Topic: "Jabal Tsur & Gua Tsur",
			Facts: `Jabal Tsur (Gunung Banteng) adalah gunung bersejarah tempat Nabi Muhammad SAW dan Abu Bakar bersembunyi selama 3 malam saat hijrah ke Madinah.

LOKASI & DATA:
• Arah: selatan Makkah, dekat Masjid Ji'ranah
• Jarak dari Masjidil Haram: ±5 km ke arah selatan
• Tinggi: sekitar 748 meter dari permukaan laut
• Lebih tinggi dan lebih terjal dari Jabal Nur
• Waktu tempuh naik: 2–3 jam (lebih sulit dari Jabal Nur)

SEJARAH:
• Tahun 622 M, saat kaum Quraisy hendak membunuh Nabi, beliau dan Abu Bakar keluar dari Makkah malam hari
• Bersembunyi di Gua Tsur selama 3 malam (3–5 Rabi'ul Awal)
• Allah SWT mengirimkan laba-laba yang menutup mulut gua dengan sarangnya dan merpati bersarang di mulut gua, sehingga kaum Quraisy mengira gua itu tidak berpenghuni
• Asma' binti Abu Bakar mengantarkan makanan, dan Abdullah bin Abu Bakar memata-matai pergerakan Quraisy

KONDISI:
• Lebih jarang dikunjungi dibanding Jabal Nur
• Jalur sangat terjal, tidak cocok untuk lansia
• Tidak ada fasilitas memadai di sekitarnya
• Pandangan ulama sama: ziarah dibolehkan tanpa ritual ibadah khusus`,
		},
	},
	{
		Triggers: []string{"masjid jin", "masjid al jin", "masjid ibrahim khalil", "masjid baiat", "masjid makkah selain haram"},
		Entry: Entry{
			Topic: "Masjid-Masjid Bersejarah di Makkah",
			Facts: `MASJID-MASJID BERSEJARAH DI MAKKAH (selain Masjidil Haram):

1. MASJID JIN (Masjid Al-Haras):
   • Lokasi: Jl. Al-Mu'abidah, dekat Makkah lama, sekitar 500 m dari Masjidil Haram
   • Peristiwa: tempat sekelompok jin mendengar bacaan Al-Quran dari Nabi Muhammad SAW (QS Al-Jin: 1-2)
   • Disebut juga Masjid Al-Jinn atau Masjid Al-Baiat

2. MASJID AISYAH / TAN'IM (Masjid Taneim):
   • Lokasi: kawasan Tan'im, ±7 km dari Masjidil Haram ke arah Madinah
   • Fungsi: MIQAT untuk penduduk Makkah atau jamaah yang ingin melakukan Umrah dari dalam kota Makkah
   • Nabi perintahkan Abdurrahman bin Abu Bakar mengantar Aisyah ke sini untuk ihram umrah
   • Bisa ditempuh dengan taksi/shuttle dari Masjidil Haram (SAR 5–15)

3. MASJID JI'RANAH:
   • Lokasi: kawasan Ji'ranah, ±22 km dari Makkah ke arah Thaif
   • Fungsi: miqat untuk jamaah yang datang dari arah Thaif/Riyadh, juga tempat Nabi berihram usai Perang Hunain
   • Nabi SAW berihram di sini untuk Umrah terakhir beliau
   • Bisa ditempuh dengan kendaraan sewa

4. MASJID KHAYF (di Mina):
   • Lokasi: di kawasan Mina, sisi utara Jamarat
   • Kapasitas besar; digunakan jamaah haji shalat berjamaah selama di Mina
   • Tempat Nabi dan banyak nabi terdahulu shalat

5. MASJID NAMIRAH (di Arafah):
   • Lokasi: perbatasan Arafah-Muzdalifah
   • Tempat Nabi menyampaikan Khotbah Haji Wada' (haji perpisahan)
   • Perhatian: bagian barat masjid ini bukan di Arafah — jamaah wajib memastikan berada di bagian timur saat wukuf`,
		},
	},
	{
		Triggers: []string{"masjid tan'im", "taneim", "miqat makkah", "umrah dari makkah", "ihram dari makkah"},
		Entry: Entry{
			Topic: "Masjid Tan'im (Miqat Penduduk Makkah)",
			Facts: `Masjid Tan'im (dikenal sebagai Masjid Aisyah) adalah miqat khusus bagi penduduk Makkah dan jamaah yang berada di dalam batas Tanah Haram dan ingin melakukan Umrah.

INFORMASI:
• Nama resmi: Masjid Tan'im / Masjid Aisyah
• Lokasi: kawasan Tan'im, ±7 km dari Masjidil Haram, arah jalan ke Madinah
• Koordinat: sekitar 21.4500° N, 39.8300° E

KAPAN PERLU KE TAN'IM:
• Jika ingin melakukan Umrah sunah tambahan selama berada di Makkah
• Jamaah yang sudah tahallul dari Umrah pertama dan ingin Umrah lagi
• Penduduk Makkah yang ingin berumrah

CARA KE TAN'IM:
• Taksi dari Masjidil Haram: SAR 10–20 (sekitar 15–20 menit)
• Ojek/shuttle: tersedia di sekitar Bab Umrah dan Ajyad
• Tidak ada bus reguler langsung, harus taksi atau sewa kendaraan

FASILITAS DI MASJID TAN'IM:
• Masjid besar berAC
• Tempat wudhu dan mandi untuk ihram
• Area parkir
• Warung/kios sederhana di sekitarnya

CATATAN: Hanya perlu ke sini jika ingin Umrah tambahan. Jamaah yang datang dari luar Makkah (misalnya dari Madinah) tidak perlu ke Tan'im — miqatnya sudah di Dzulhulaifah/Bir Ali.`,
		},
	},

	// =========================================================
	// HAJI — ARAFAH, MINA, MUZDALIFAH, JAMARAT
	// =========================================================
	{
		Triggers: []string{"arafah", "wukuf", "padang arafah", "wukuf arafah", "9 dzulhijjah"},
		Entry: Entry{
			Topic: "Wukuf di Arafah",
			Facts: `Wukuf di Arafah adalah puncak dan rukun terpenting Haji. "Al-Hajju Arafah" — Haji itu adalah Arafah.

WAKTU WUKUF:
• Mulai: tergelincir matahari (Zuhur) pada 9 Dzulhijjah
• Berakhir: terbit fajar (Subuh) pada 10 Dzulhijjah
• Minimal: hadir di Arafah walau sesaat dalam rentang waktu ini
• Wukuf malam hari saja (setelah Maghrib – sebelum Subuh) sudah sah tapi harus membayar dam

LOKASI ARAFAH:
• Terletak ±22 km timur Makkah
• Luas: sekitar 10 km²
• Jabal Rahmah: bukit di tengah padang Arafah, tempat Nabi berkhutbah
• Batas Arafah ditandai rambu jelas — jamaah WAJIB berada dalam batas ini

AMALAN DI ARAFAH:
• Shalat Zuhur dan Ashar dijama' (digabung) dan diqashar di awal waktu Zuhur
• Berdoa sebanyak-banyaknya — ini waktu paling mustajab sepanjang tahun
• Membaca talbiyah, dzikir, istighfar
• Doa terbaik: "Laa ilaha illallah wahdahu laa syariikalah, lahul mulku wa lahul hamdu wa huwa 'ala kulli syai'in qadir"

MASJID NAMIRAH:
• Berada di perbatasan Arafah-Muzdalifah
• Imam shalat Jumat di Arafah: Khotbah Haji dan shalat Zuhur+Ashar dijama' qashar
• Perhatian: bagian barat Masjid Namirah berada DI LUAR Arafah — tidak sah untuk wukuf

SETELAH WUKUF:
• Jamaah menuju Muzdalifah (Masyar Al-Haram) setelah Maghrib pada 9 Dzulhijjah
• Dianjurkan berangkat setelah matahari terbenam`,
		},
	},
	{
		Triggers: []string{"muzdalifah", "masyar", "masyar al haram", "batu kerikil", "mabit muzdalifah"},
		Entry: Entry{
			Topic: "Muzdalifah",
			Facts: `Muzdalifah (Masyar Al-Haram) adalah kawasan antara Arafah dan Mina, tempat jamaah haji bermalam (mabit) setelah wukuf.

WAKTU DI MUZDALIFAH:
• Datang: malam 10 Dzulhijjah (setelah Maghrib dari Arafah)
• Mabit (bermalam): minimal hingga tengah malam — menginap lebih baik
• Shalat Maghrib dan Isya dijama' ta'khir (digabung di waktu Isya) dan diqashar
• Berangkat ke Mina: setelah tengah malam atau setelah Subuh (lebih afdhal setelah Subuh)

AMALAN DI MUZDALIFAH:
• Shalat Maghrib+Isya jama' ta'khir qashar
• Tidur dan istirahat (ini adalah sunnah — Nabi tidur di sini)
• Mengumpulkan batu kerikil untuk melempar Jamarat

PENGAMBILAN BATU KERIKIL:
• Ukuran: sebesar biji kacang tanah (tidak terlalu kecil, tidak terlalu besar)
• Jumlah yang perlu dikumpulkan: minimal 70 butir (49 wajib, sisanya cadangan)
  - 10 Dzulhijjah: 7 butir (untuk Jumratul Aqabah)
  - 11 Dzulhijjah: 21 butir (7 untuk tiap jumrah × 3)
  - 12 Dzulhijjah: 21 butir (jika nafar awal) atau
  - 13 Dzulhijjah: 21 butir lagi (jika nafar tsani = 70 total)
• Boleh mengambil batu di Muzdalifah ATAU di Mina — tidak harus di Muzdalifah

PENGECUALIAN:
• Lansia, sakit, wanita, anak-anak boleh meninggalkan Muzdalifah setelah tengah malam`,
		},
	},
	{
		Triggers: []string{"mina", "kemah mina", "tenda mina", "mabit mina", "hari tasyrik"},
		Entry: Entry{
			Topic: "Mina",
			Facts: `Mina adalah kawasan perkemahan di dekat Makkah, tempat jamaah haji bermalam selama hari-hari Tasyrik.

LOKASI:
• Jarak dari Masjidil Haram: ±5 km ke arah timur
• Luas: sekitar 4 km²
• Dikenal sebagai "Kota Tenda" — penuh tenda AC permanen dari pemerintah Saudi

HARI-HARI DI MINA:
• 8 Dzulhijjah (Hari Tarwiyah): jamaah datang ke Mina, mabit sunnah
• 10 Dzulhijjah (Hari Nahar/Idul Adha): kembali ke Mina setelah dari Arafah-Muzdalifah, melempar Jamarat, menyembelih hewan kurban, tahallul awal
• 11–12 Dzulhijjah (Hari Tasyrik 1 dan 2): mabit di Mina, melempar Jamarat
• 13 Dzulhijjah (Hari Tasyrik 3): bagi yang nafar tsani (tidak nafar awal), melempar Jamarat

NAFAR (kepulangan dari Mina):
• Nafar Awal: meninggalkan Mina sebelum Maghrib pada 12 Dzulhijjah (tidak wajib melempar 13 Dzulhijjah)
• Nafar Tsani: bermalam di Mina sampai 13 Dzulhijjah, melempar, baru kembali ke Makkah — lebih afdhal

FASILITAS MINA:
• Tenda: permanen, berAC, kode-kode tenda diberikan saat pendaftaran haji
• Toilet: tersebar di setiap blok
• Transportasi: shuttle bus resmi pemerintah Saudi menghubungkan Mina–Muzdalifah–Arafah–Makkah (gratis)
• Makanan: catering dari travel masing-masing (sudah termasuk paket haji)`,
		},
	},
	{
		Triggers: []string{"jamarat", "jumrah", "melempar jumrah", "lempar batu", "lempar setan", "ramyu al jamarat"},
		Entry: Entry{
			Topic: "Melempar Jamarat",
			Facts: `Melempar Jamarat adalah ritual haji wajib, melambangkan pengusiran setan sebagaimana dilakukan Nabi Ibrahim.

TIGA JAMARAT (pilar):
1. Jumratul Ula (Jamarat Kecil / Sugra) — paling jauh dari Makkah
2. Jumratul Wustha (Jamarat Tengah) — di tengah
3. Jumratul Aqabah (Jamarat Besar / Kubra) — paling dekat Makkah, paling penting

JADWAL PELEMPARAN:
• 10 Dzulhijjah: HANYA Jumratul Aqabah, 7 batu, setelah tengah malam hingga sebelum Subuh 11 Dzulhijjah — waktu afdhal setelah Subuh s/d Zuhur
• 11 Dzulhijjah: ketiga Jumrah (Ula → Wustha → Aqabah), masing-masing 7 batu — waktu: Zuhur hingga tengah malam
• 12 Dzulhijjah: ketiga Jumrah (Ula → Wustha → Aqabah), masing-masing 7 batu — harus selesai sebelum Maghrib bagi Nafar Awal
• 13 Dzulhijjah (jika Nafar Tsani): ketiga Jumrah, masing-masing 7 batu

CARA MELEMPAR:
1. Berdiri menghadap Jamarat yang dituju
2. Lemparkan batu satu per satu (bukan sekaligus)
3. Setiap batu: ucapkan "Bismillah Allahu Akbar"
4. Batu harus masuk ke dalam bak/kubah Jamarat untuk sah
5. Setelah Jumrah Ula dan Wustha: berdiri menghadap kiblat dan berdoa panjang
6. Setelah Jumratul Aqabah (10 Dzulhijjah): tidak perlu berdoa, langsung pergi

BANGUNAN JAMARAT:
• Jembatan Jamarat (Jisr al-Jamarat) adalah struktur 5 lantai ultramodern
• Setiap jamarat berbentuk pilar oval memanjang (bukan bulat lagi) dengan bak penampung besar
• Kapasitas: 300.000 jamaah/jam
• Ada elevator dan eskalator di setiap sisi

WAKTU TERAMAN DAN TERHINDAR DESAKAN:
• Hindari pukul 12.00–16.00 (paling panas dan padat)
• Waktu terbaik: setelah Isya hingga tengah malam atau setelah Subuh`,
		},
	},
	{
		Triggers: []string{"kurban haji", "dam haji tamattu", "menyembelih haji", "hewan kurban makkah"},
		Entry: Entry{
			Topic: "Kurban & Dam Haji",
			Facts: `Penyembelihan hewan kurban (hadyu) wajib bagi jamaah Haji Tamattu' dan Qiran.

JENIS HEWAN YANG SAH:
• Kambing/domba: seekor untuk 1 orang
• Sapi/kerbau: seekor untuk 7 orang
• Unta: seekor untuk 7 orang

WAKTU PENYEMBELIHAN:
• Mulai: setelah shalat Idul Adha (10 Dzulhijjah)
• Berakhir: akhir Hari Tasyrik (13 Dzulhijjah sebelum Maghrib)

TEMPAT PENYEMBELIHAN:
• Harus di dalam batas Tanah Haram (Makkah/Mina)
• Abatoir (rumah potong hewan) di Mina dikelola pemerintah Saudi: Islamic Development Bank (IDB) mengelola pemotongan massal
• Jamaah biasanya menggunakan voucher/kupon yang dibeli melalui travel agen atau bank

CARA MEMBAYAR DAM:
1. Melalui travel agen (sudah termasuk paket haji — konfirmasi)
2. Beli voucher di Bank Al-Rajhi atau bank lain di Makkah
3. Langsung ke abatoir di Mina
4. Lembaga resmi IDB (online)

URUTAN SETELAH MELEMPAR JAMARAT (10 Dzulhijjah):
1. Lempar Jumratul Aqabah
2. Menyembelih hewan kurban (atau konfirmasi kupon)
3. Tahallul awal: cukur/potong rambut → boleh lepas ihram, ganti pakaian biasa, boleh memakai wangi-wangian KECUALI jimak
4. Tawaf Ifadhah + Sa'i
5. Tahallul tsani: semua larangan ihram gugur termasuk jimak`,
		},
	},
	{
		Triggers: []string{"tawaf wada", "tawaf perpisahan", "sebelum pulang", "meninggalkan makkah"},
		Entry: Entry{
			Topic: "Tawaf Wada (Tawaf Perpisahan)",
			Facts: `Tawaf Wada adalah tawaf perpisahan yang dilakukan sebelum meninggalkan Makkah, hukumnya wajib bagi jamaah yang tinggal di luar Makkah.

HUKUM:
• Wajib bagi jamaah dari luar Tanah Haram (termasuk seluruh jamaah Indonesia)
• Meninggalkannya wajib membayar dam (seekor kambing)
• Tidak wajib bagi penduduk Makkah

WAKTU TAWAF WADA:
• Dilakukan sesaat sebelum berangkat meninggalkan Makkah
• Tidak boleh terlalu lama tinggal setelah Tawaf Wada (maks beberapa jam)
• Jika terpaksa menginap setelah Tawaf Wada, dianjurkan mengulangi tawaf

TATA CARA:
• Sama dengan tawaf biasa: 7 putaran, Ka'bah di kiri, mulai dari Hajar Aswad
• Tidak ada raml (lari-lari kecil) dan tidak ada idhthiba' (buka bahu)
• Setelah 7 putaran: shalat 2 rakaat di Maqam Ibrahim, minum zamzam, doa di Multazam
• Lalu pergi tanpa menoleh ke belakang (sunnah)

PENGECUALIAN:
• Wanita yang sedang haid/nifas: tidak wajib melakukan Tawaf Wada (dan tidak ada dam)
• Cukup berhenti di pintu masjid dan berdoa perpisahan

DOA SAAT MENINGGALKAN MASJIDIL HARAM:
"Allahumma inni as'aluka an tubarika li fi safari wa an tarzuqani 'awdatan mabruurah ila baitikal haram"`,
		},
	},

	// =========================================================
	// MASJID NABAWI & MADINAH
	// =========================================================
	{
		Triggers: []string{"masjid nabawi", "madinah", "kota madinah", "masjid nabi", "masjid rasul"},
		Entry: Entry{
			Topic: "Masjid Nabawi",
			Facts: `Masjid Nabawi adalah masjid kedua paling suci dalam Islam, dibangun oleh Nabi Muhammad SAW sendiri di Madinah.

DATA UMUM:
• Lokasi: pusat kota Madinah Al-Munawwarah, Arab Saudi
• Dibangun: tahun pertama Hijriyah (622 M) oleh Nabi SAW bersama para sahabat
• Luas saat ini: lebih dari 400.000 m² (setelah ekspansi terakhir)
• Kapasitas: lebih dari 1 juta jamaah (dalam area tertutup dan plaza)
• Jumlah pintu: 85+ pintu
• Kubah Hijau (al-Qubbah al-Khadra): kubah hijau ikonik yang menutupi makam Nabi SAW
• Payung Raksasa: 250 payung hidrolik di area halaman yang membuka-tutup otomatis

KEUTAMAAN:
• Satu shalat di Masjid Nabawi = 1.000 shalat di masjid lain (selain Masjidil Haram)
• Termasuk 3 masjid yang dianjurkan safar ibadah

AREA-AREA PENTING:
• Raudhah: area antara mimbar dan makam Nabi, taman surga
• Makam Rasulullah SAW, Abu Bakar, dan Umar
• Mimbar: tempat Nabi berkhotbah (mimbar asli dari kayu kurma)
• Tempat wuquf Nabi shalat (titik pertama kiblat sebelum diubah ke Makkah)
• Area Wanita: bagian tersendiri dengan akses ke Raudhah (jadwal bergantian)

WAKTU OPERASIONAL:
• Masjid buka 24 jam
• Raudhah: dibagi berdasarkan waktu (pria dan wanita bergantian)
• Raudhah pria: biasanya open hampir sepanjang hari; antre sangat panjang
• Raudhah wanita: jadwal tertentu — konfirmasi dengan mutawwif setempat

FASILITAS:
• AC sentral
• Kursi roda dan skuter listrik (berbayar)
• Toilet dan tempat wudhu bawah tanah di plaza
• Toko resmi, perpustakaan, pusat informasi`,
		},
	},
	{
		Triggers: []string{"raudhah", "taman surga", "raudah", "raudhatul jannah"},
		Entry: Entry{
			Topic: "Raudhah",
			Facts: `Raudhah (Raudhatul Jannah = Taman Surga) adalah area paling mulia di Masjid Nabawi.

BATAS RAUDHAH:
• Dari: mimbar Nabi Muhammad SAW
• Hingga: makam/kamar Nabi (area barat makam)
• Luas: sekitar 22 meter × 15 meter
• Ditandai: karpet berwarna HIJAU (berbeda dari karpet merah area lain)

KEUTAMAAN:
• Hadits Nabi: "Antara rumahku dan mimbarku adalah taman dari taman-taman surga."
• Tempat paling mustajab di Masjid Nabawi
• Shalat dan berdoa di sini sangat dianjurkan

CARA MASUK RAUDHAH:
Untuk PRIA:
• Masuk melalui pintu-pintu sisi barat Masjid Nabawi
• Antri — bisa sangat panjang terutama setelah shalat Subuh dan Asar
• Koordinasikan dengan mutawwif/pembimbing haji
• Waktu paling memungkinkan: tengah malam hingga Subuh

Untuk WANITA:
• Hanya pada waktu-waktu khusus yang dijadwalkan
• Biasanya pagi hari (setelah Subuh) dan sore hari — konfirmasi dengan petugas setempat
• Ada petugas wanita (askarah) yang memandu

AMALAN DI RAUDHAH:
• Shalat 2 rakaat (niat shalat sunnah tahiyyatul masjid atau mutlak)
• Berdoa dengan khusyuk — ini tempat mustajab
• Bisa menyentuh/melihat makam Nabi dari luar pagar

MAKAM RASULULLAH:
• Berada di dalam kamar yang dahulu adalah rumah Aisyah RA
• Tertutupi kubah hijau, dikelilingi pagar emas
• Di dalamnya juga dimakamkan Abu Bakar Ash-Shiddiq dan Umar bin Khattab
• Jamaah mengucapkan salam kepada Nabi: "Assalamu'alaika ya Rasulallah..."`,
		},
	},
	{
		Triggers: []string{"makam baqi", "pemakaman baqi", "jannat baqi", "jannatul baqi"},
		Entry: Entry{
			Topic: "Jannatulbaqi (Pemakaman Baqi)",
			Facts: `Jannatulbaqi (Baqi Al-Gharqad) adalah pemakaman Islam bersejarah yang berdampingan dengan Masjid Nabawi.

LOKASI:
• Langsung bersebelahan dengan sisi timur Masjid Nabawi
• Dapat diakses dari pintu timur masjid

YANG DIMAKAMKAN DI BAQI:
• Siti Khadijah binti Khuwailid (istri pertama Nabi) — meski ada yang mengatakan di Makkah
• Ibrahim bin Muhammad (putra Nabi dari Mariyah al-Qibtiyyah)
• Aisyah RA dan istri-istri Nabi lainnya
• Utsman bin Affan (Khalifah ke-3)
• Hasan bin Ali (cucu Nabi)
• Fatimah az-Zahra (putri Nabi) — sebagian riwayat
• Ribuan sahabat Rasulullah SAW
• Ribuan keluarga sahabat dan tabi'in

SEJARAH:
• Pemakaman ini ada sejak masa Nabi
• Nabi SAW sering berziarah ke sini dan mengajarkan doa untuk ahli kubur
• Sempat dihancurkan pemerintah Saudi pada 1925 (bangunan/kubah di atasnya), kini hanya batu nisan sederhana
• Berziarah ke Baqi adalah sunnah yang dianjurkan saat di Madinah

CARA ZIARAH:
• Waktu buka: pagi (setelah Subuh) dan sore (setelah Asar), jadwal berubah-ubah
• Pria dan wanita bergantian
• Doa ziarah kubur: "Assalamu 'alaikum ahlad-diyar minal mu'minina wal muslimin..."
• Tidak boleh: berdoa kepada yang sudah meninggal, bersujud ke kubur, menaburkan bunga`,
		},
	},
	{
		Triggers: []string{"masjid quba", "quba", "masjid pertama", "masjid quba madinah"},
		Entry: Entry{
			Topic: "Masjid Quba",
			Facts: `Masjid Quba adalah masjid pertama yang dibangun dalam sejarah Islam, didirikan oleh Nabi Muhammad SAW saat tiba di Madinah dalam perjalanan hijrah.

LOKASI:
• Kawasan Quba, ±5–6 km selatan Masjid Nabawi
• Dapat ditempuh dengan bus, taksi, atau shuttle dari area Masjid Nabawi

SEJARAH:
• Dibangun oleh Nabi SAW sesaat setelah tiba di Madinah (622 M), sebelum memasuki kota Madinah
• Nabi ikut langsung meletakkan batu pertama
• Ayat Al-Quran: "Masjid yang didirikan atas dasar takwa sejak hari pertama" (QS At-Taubah: 108)

KEUTAMAAN:
• Shalat 2 rakaat di Masjid Quba pahalanya setara pahala Umrah (HR Tirmidzi, Ibnu Majah)
• Nabi SAW setiap hari Sabtu (ada yang menyebut setiap Senin) datang ke sini dan shalat 2 rakaat
• Dianjurkan bagi setiap jamaah yang mengunjungi Madinah untuk shalat di sini

KONDISI SEKARANG:
• Bangunan modern yang besar dan megah, direnovasi berkali-kali
• Kapasitas: cukup besar, bisa menampung ribuan jamaah
• Fasilitas: wudhu, toilet, AC, area parkir
• Wanita boleh masuk dan shalat di area terpisah

CARA KE MASJID QUBA:
• Bus Saptco: rute khusus dari terminal dekat Masjid Nabawi
• Taksi: ±SAR 15–25 dari area hotel Nabawi
• Jalan kaki: terlalu jauh, tidak disarankan`,
		},
	},
	{
		Triggers: []string{"masjid qiblatayn", "masjid dua kiblat", "qiblatain", "perpindahan kiblat"},
		Entry: Entry{
			Topic: "Masjid Qiblatayn",
			Facts: `Masjid Qiblatayn (Masjid Dua Kiblat) adalah masjid bersejarah di Madinah tempat turunnya perintah perpindahan kiblat dari Baitul Maqdis ke Ka'bah.

LOKASI:
• ±4–5 km barat laut Masjid Nabawi
• Dapat ditempuh dengan taksi (SAR 15–25) atau bus wisata

PERISTIWA BERSEJARAH:
• Tahun kedua Hijriyah (sekitar 623–624 M)
• Nabi SAW sedang shalat Zuhur atau Asar menghadap Baitul Maqdis (Yerusalem)
• Di tengah shalat, turun wahyu QS Al-Baqarah 144: "Maka palingkanlah wajahmu ke arah Masjidil Haram"
• Nabi dan para sahabat langsung berbalik arah ke Makkah di tengah shalat
• Satu shalat dikerjakan dengan dua kiblat — itulah asal nama "Dua Kiblat"

KONDISI SEKARANG:
• Masjid modern yang sudah direnovasi total
• Kapasitas besar, ada area wanita terpisah
• Kiblat sekarang tentu ke Makkah

CATATAN: Tidak ada shalat khusus yang disunnahkan di sini, namun ziarah ke tempat ini sebagai mengenal sejarah Islam dibolehkan dan bermanfaat.`,
		},
	},
	{
		Triggers: []string{"jabal uhud", "gunung uhud", "perang uhud", "syuhada uhud", "makam hamzah"},
		Entry: Entry{
			Topic: "Jabal Uhud & Makam Syuhada",
			Facts: `Jabal Uhud adalah gunung bersejarah di Madinah, tempat berlangsungnya Perang Uhud (625 M).

LOKASI:
• ±4–5 km utara Masjid Nabawi
• Dapat ditempuh dengan bus wisata, taksi (SAR 20–30), atau shuttle ziarah

DATA FISIK:
• Panjang gunung: sekitar 7 km
• Tinggi: sekitar 1.077 meter dari permukaan laut
• Berwarna merah-kemerahan (batu granit)
• Hadits Nabi: "Uhud adalah gunung yang mencintai kami dan kami mencintainya"

PERANG UHUD (3 Syawal, 3 H / 625 M):
• Kaum Muslimin (700 orang) vs Quraisy (3.000 orang)
• Awalnya kaum Muslim menang, namun pasukan pemanah meninggalkan pos sebelum perang selesai
• Khalid bin Walid (saat itu di pihak Quraisy) memanfaatkan celah tersebut
• 70 sahabat syahid, termasuk Hamzah bin Abdul Muthallib (paman Nabi)
• Nabi SAW terluka di wajah dan patah beberapa gigi

MAKAM SYUHADA UHUD:
• Para syuhada Uhud dimakamkan di kaki Jabal Uhud
• Makam Hamzah bin Abdul Muthallib: paling menonjol, bertanda/kubah kecil
• Nabi SAW biasa berziarah ke sini dan mendoakan para syuhada
• Doa ziarah kubur syuhada dianjurkan saat berkunjung

AMALAN SAAT ZIARAH:
• Berdiri di depan makam, ucapkan salam
• Berdoa untuk para syahid
• Tidak boleh: bersujud ke kubur, meminta sesuatu kepada yang meninggal
• Dianjurkan melihat lokasi pos pemanah di bukit kecil (Jabal Ainain) dan merenungi hikmah Uhud`,
		},
	},
	{
		Triggers: []string{"ziarah madinah", "tempat ziarah madinah", "wisata madinah", "itinerary madinah"},
		Entry: Entry{
			Topic: "Tempat Ziarah di Madinah",
			Facts: `DAFTAR LENGKAP TEMPAT ZIARAH DI MADINAH:

WAJIB / SANGAT DIANJURKAN:
1. Masjid Nabawi — shalat, berdoa, ziarah makam Nabi
2. Raudhah — shalat & doa di taman surga
3. Masjid Quba — shalat 2 rakaat = pahala Umrah
4. Jannatulbaqi — ziarah makam para sahabat

SANGAT DIANJURKAN:
5. Jabal Uhud & Makam Syuhada — mengenang perjuangan
6. Masjid Qiblatayn — sejarah perpindahan kiblat
7. Sumur Aris (Bir Utsman) — sumur yang dibeli Utsman bin Affan dan diwakafkan
8. Masjid Abu Bakar / Masjid Ghamamah — tempat Nabi shalat Idul Fitri dan shalat minta hujan

BOLEH DIKUNJUNGI:
9. Masjid Ali bin Abi Thalib
10. Masjid Bilal
11. Masjid Fatimah
12. Pasar Kurma Madinah — membeli kurma Ajwa dan varietas lain
13. Kebun Kurma — beberapa kebun membuka wisata edukasi
14. Museum Madinah (Al-Madina Museum) — sejarah dan artefak

TIPS ZIARAH MADINAH:
• Umumnya disediakan jadwal ziarah oleh travel/kloter
• Gunakan bus wisata yang ada pemandunya (mutawwif)
• Urutan ideal: Masjid Nabawi → Raudhah → Quba → Baqi → Uhud
• Gunakan busana sopan dan rapi (termasuk di luar masjid)
• Tidak disarankan ziarah sendiri tanpa panduan untuk pertama kali`,
		},
	},

	// =========================================================
	// TRANSPORTASI & AKOMODASI
	// =========================================================
	{
		Triggers: []string{"transportasi makkah", "bus makkah", "saptco", "shuttle makkah", "taksi makkah", "haramain", "kereta haramain"},
		Entry: Entry{
			Topic: "Transportasi di Makkah & Madinah",
			Facts: `TRANSPORTASI DI MAKKAH:

KERETA HARAMAIN (Haramain High Speed Railway):
• Rute: Makkah – Jeddah (King Abdulaziz Airport) – Madinah
• Kecepatan: hingga 300 km/jam
• Durasi Makkah–Jeddah: ±25 menit; Makkah–Madinah: ±2 jam
• Stasiun Makkah: Mashaer Al-Muqaddasa (jauh dari Masjidil Haram, perlu taksi/shuttle)
• Tiket: beli online (saptco.com.sa) atau di stasiun
• Harga: SAR 50–200 tergantung kelas dan waktu

BUS SAPTCO (ANTAR KOTA):
• Bus pemerintah Saudi yang murah dan terpercaya
• Rute Makkah–Jeddah: sering, sekitar SAR 20–30
• Rute Makkah–Madinah: via jalan raya, sekitar 6–7 jam, SAR 50–80
• Terminal bus utama Makkah: dekat Ajyad

BUS LOKAL MAKKAH:
• Shuttle bus Masjidil Haram: banyak jalur menghubungkan hotel-hotel ke masjid
• Bus mini di sekitar Masjidil Haram (jalur tertentu)

TAKSI & UBER/CAREEM:
• Taksi argometer: SAR 5–10 dalam kota
• Uber/Careem: tersedia, bisa dipesan via app — lebih terpercaya untuk wisatawan
• Untuk Mina–Arafah–Muzdalifah saat haji: bus khusus resmi (gratis bagi jamaah resmi)

TRANSPORTASI DI MADINAH:
• Bus hijau (shuttle Masjid Nabawi): gratis, banyak rute dari hotel
• Taksi dalam kota: SAR 10–25 untuk sebagian besar tujuan
• Careem/Uber: tersedia
• Bus ziarah: paket dari travel agent untuk keliling tempat bersejarah`,
		},
	},
	{
		Triggers: []string{"hotel makkah", "penginapan makkah", "akomodasi makkah", "hotel dekat masjidil haram"},
		Entry: Entry{
			Topic: "Akomodasi di Makkah",
			Facts: `ZONA HOTEL DI MAKKAH BERDASARKAN JARAK KE MASJIDIL HARAM:

ZONA 1 — 0–500 m (Bisa Jalan Kaki):
• Abraj Al-Bait (Clocktower): langsung di atas/depan Masjidil Haram — Conrad, Fairmont, Swissôtel, Mövenpick
• Hilton Makkah Convention Hotel: sisi barat laut (Bab Umrah)
• Sheraton Makkah Jabal Al-Ka'aba
• Harga: SAR 500–5.000+/malam (tergantung musim)

ZONA 2 — 500 m–1,5 km:
• Pullman ZamZam Makkah (sisi timur, dekat Safa)
• Millennium Makkah Al Aqeeq
• Dar Al Tawhid Intercontinental
• Harga: SAR 300–1.500/malam

ZONA 3 — 1,5–3 km:
• Hotel-hotel di sepanjang Jl. Ibrahim Al-Khalil dan Ajyad
• Banyak hotel bintang 3–4 paket haji/umrah
• Harga: SAR 100–500/malam
• Shuttle bus ke masjid biasanya disediakan

TIPS MEMILIH HOTEL:
• Jamaah paket umrah/haji: hotel sudah ditentukan travel agent
• Pastikan konfirmasi jarak ke Masjidil Haram sebelum booking
• Musim haji (Dzulhijjah): harga melonjak 3–10x lipat
• Ramadan (terutama 10 hari terakhir): sangat padat, pesan jauh-jauh hari
• Umroh biasa di luar musim haji: relatif mudah, banyak pilihan

FASILITAS YANG PERLU DICEK:
• Shuttle ke Masjidil Haram (gratis atau berbayar?)
• Petunjuk kiblat di kamar
• Sajadah di kamar
• Restoran halal (sudah standar di Makkah)
• Penyimpanan koper saat check-out`,
		},
	},
	{
		Triggers: []string{"hotel madinah", "penginapan madinah", "akomodasi madinah", "hotel dekat masjid nabawi"},
		Entry: Entry{
			Topic: "Akomodasi di Madinah",
			Facts: `ZONA HOTEL DI MADINAH BERDASARKAN JARAK KE MASJID NABAWI:

ZONA 1 — 0–300 m (Bisa Jalan Kaki):
• Anwar Al Madinah Mövenpick: sangat dekat pintu utama
• Hilton Madinah: berhadapan langsung dengan masjid
• Dar Al Iman Intercontinental
• Al Nakheel Hotel
• Harga: SAR 400–3.000+/malam

ZONA 2 — 300 m–1 km:
• Banyak pilihan bintang 3–5 di area lingkar Masjid Nabawi
• Harga: SAR 200–800/malam

ZONA 3 — 1–3 km:
• Area Aziziyah Madinah, lebih murah
• Umumnya tersedia shuttle bus
• Harga: SAR 80–300/malam

TIPS:
• Hotel paling dekat Raudhah: Hilton dan Mövenpick sisi utara
• Jalur ke Raudhah: area pintu 21–24 (sisi barat laut masjid) untuk pria
• Wanita: periksa jadwal Raudhah dan konfirmasi akses dari hotel
• Area hotel timur masjid (Bab Salam): dekat pintu masuk ziarah makam Nabi untuk pria

FASILITAS STANDAR HOTEL MADINAH:
• Petunjuk kiblat (ada sticker di langit-langit/dinding)
• Sajadah di setiap kamar
• Jadwal shalat di kamar atau app tersedia
• Buffet halal (sarapan biasanya termasuk)`,
		},
	},

	// =========================================================
	// MAKANAN & BELANJA
	// =========================================================
	{
		Triggers: []string{"makanan makkah", "makan makkah", "kuliner makkah", "restoran makkah", "makan madinah"},
		Entry: Entry{
			Topic: "Makanan & Kuliner di Makkah dan Madinah",
			Facts: `MAKANAN & KULINER DI MAKKAH DAN MADINAH:

MAKANAN KHAS / POPULER:
• Kabsa: nasi berbumbu khas Arab, dengan daging kambing/ayam, saffron, dan rempah — makanan nasional Saudi
• Mandi: daging kambing/ayam diasap dalam tanah atau oven khusus di atas nasi
• Jareesh: biji gandum dihancurkan dan dimasak dengan bumbu, mirip bubur gurih
• Mutabbaq: martabak tipis isi daging/telur/keju
• Shawarma: kebab daging iris, banyak gerobak di jalanan
• Falafel: gorengan dari bola kacang Arab
• Hummus: pasta kacang Arab, dimakan dengan roti pita
• Luqaimat: bola gorengan manis dengan madu/sirup kurma

MINUMAN:
• Qahwa: kopi Arab dengan kapulaga (berwarna kuning keemasan, tidak pahit)
• Karak Chai: teh susu kental dengan rempah — favorit di warung pinggir jalan
• Air Zamzam: gratis di seluruh masjid, tersedia dalam gelas plastik dan dispenser
• Jus delima/kurma: banyak tersedia

KURMA:
• Ajwa (Madinah): jenis terbaik, disebut dalam hadits Nabi sebagai obat
• Medjool: besar dan manis
• Sukkari: manis seperti madu, kuning kecokelatan
• Safawi, Khalas, Ruthab: varietas populer lainnya
• Beli kurma di Pasar Kurma Madinah (paling lengkap dan fresh) atau toko-toko sekitar hotel

TEMPAT MAKAN POPULER:
• Al-Baik: restoran ayam goreng cepat saji legendaris Saudi, ada di Makkah & Madinah
• Kudu, Herfy: fast food lokal Saudi
• Mall-mall besar di Makkah (Abraj Al-Bait Mall): food court internasional
• Resto nasi Padang/Indonesia: tersebar di sekitar hotel-hotel zona jamaah Indonesia
• Restoran India dan Pakistan: sangat banyak di sekitar hotel di Makkah & Madinah

TIPS:
• Semua makanan di Makkah dan Madinah sudah halal — tidak perlu khawatir
• Harga makanan: SAR 15–60 untuk makanan berat (sekitar Rp 60.000–240.000)
• Supermarket Carrefour dan Danube tersedia di mall untuk kebutuhan harian`,
		},
	},
	{
		Triggers: []string{"belanja makkah", "oleh oleh", "oleh-oleh", "souvenir makkah", "souvenir madinah", "beli apa makkah"},
		Entry: Entry{
			Topic: "Belanja & Oleh-Oleh di Makkah dan Madinah",
			Facts: `OLEH-OLEH WAJIB DARI MAKKAH & MADINAH:

MAKANAN & MINUMAN:
• Kurma Ajwa (Madinah): paling dicari, harga SAR 20–200/kg tergantung kualitas
• Kurma Medjool, Sukkari, Safawi: alternatif lebih terjangkau
• Air Zamzam: dibeli di toko resmi (kemasan 5 liter SAR 10–20), bukan dikemas sendiri
• Kopi Arab (Qahwa): kemasan bubuk atau biji, SAR 10–30
• Cokelat & permen Arab: banyak di toko souvenir
• Madu Arab: kualitas tinggi, harga SAR 30–200

PAKAIAN & AKSESORIS:
• Baju gamis Saudi (thobe): putih untuk pria, SAR 30–200
• Abaya (jubah hitam wanita) + kaftan: SAR 30–300
• Peci Arab (keffiyeh/ghutra): SAR 10–50
• Tasbih kayu, kristal, atau giok: SAR 10–100
• Sajadah travel: SAR 20–80

PARFUM & WEWANGIAN:
• Parfum Oud (agarwood): khas Arab, harga SAR 50–2.000 — beli di toko parfum terpercaya
• Bukhoor (kayu wewangian untuk dibakar): SAR 20–100
• Air mawar: SAR 10–30

SOUVENIR KEAGAMAAN:
• Al-Quran edisi Madinah (cetakan resmi Kerajaan Saudi): bisa dapat gratis di Masjid Nabawi
• Tafsir dan buku Islam: toko buku sekitar masjid
• Kaligrafi hiasan dinding: SAR 20–200
• Replika Ka'bah, jam makkah, miniatur masjid: SAR 10–100

TEMPAT BELANJA:
Makkah:
• Abraj Al-Bait Mall (dalam Clocktower): mall besar, brand internasional
• Pasar tradisional sekitar Masjidil Haram (Ajyad, dekat Bab Umrah)
• Toko-toko di jalur pejalan kaki Ibrahim Al-Khalil

Madinah:
• Pasar Kurma Madinah (Al-Qurma): dekat Masjid Nabawi, paling komplit
• Bazaar sekitar Masjid Nabawi
• Anbaath Mall

TIPS:
• Tawar harga di pasar tradisional — lazim di Arab Saudi
• Beli air Zamzam di toko resmi atau bandara (bukan di sumur langsung — dilarang)
• Batas bawaan pesawat untuk kurma dan makanan: sesuaikan dengan maskapai (biasanya 30 kg total)`,
		},
	},

	// =========================================================
	// KESEHATAN & KESELAMATAN
	// =========================================================
	{
		Triggers: []string{"kesehatan umrah", "sakit di makkah", "klinik makkah", "cuaca makkah", "dehidrasi makkah", "tips kesehatan"},
		Entry: Entry{
			Topic: "Kesehatan & Keselamatan di Makkah",
			Facts: `TIPS KESEHATAN UNTUK JAMAAH UMRAH DAN HAJI:

CUACA & IKLIM:
• Makkah beriklim gurun: sangat panas dan kering
• Suhu musim panas (April–Oktober): 35–45°C, bisa mencapai 48°C
• Suhu musim dingin (November–Maret): 20–35°C (relatif lebih nyaman untuk umrah)
• Kelembaban: sangat rendah (20–40%) — penyebab utama dehidrasi

PENCEGAHAN DEHIDRASI:
• Minum air MINIMAL 500 ml/jam saat di luar ruangan
• Air Zamzam tersedia gratis di seluruh masjid — manfaatkan
• Bawa botol minum sendiri (isi ulang di dispenser Zamzam)
• Hindari kafein dan minuman bersoda berlebihan
• Tanda dehidrasi: pusing, bibir kering, urin berwarna gelap → segera minum dan cari tempat teduh

PERLENGKAPAN WAJIB:
• Payung kecil (untuk siang hari di luar masjid)
• Kipas kecil portabel
• Sunscreen SPF 50+ (terutama untuk kulit sensitif)
• Sandal atau alas kaki kuat (lantai luar masjid SANGAT panas siang hari — bisa menyebabkan luka bakar)
• Masker (terutama saat kepadatan tinggi)
• Obat-obatan pribadi: antasida, paracetamol, vitamin C, obat diare, plester kaki

KLINIK & FASILITAS KESEHATAN:
• Klinik di Masjidil Haram: tersedia 24 jam di beberapa titik dalam masjid
• Rumah Sakit Al-Noor: ±2 km dari Masjidil Haram, melayani jamaah haji/umrah
• RS Al-Zahir: dekat area Ajyad
• Paramedis bersepeda motor: berpatroli di area mataf selama puncak kepadatan
• Layanan darurat: hubungi petugas askar terdekat atau call 911 (Arab Saudi)

VAKSINASI WAJIB (SEBELUM BERANGKAT):
• Meningitis ACYW135: wajib, minimal 2–4 minggu sebelum keberangkatan (di kantor kesehatan/klinik khusus)
• Influenza: sangat dianjurkan
• COVID-19: sesuai kebijakan Saudi yang berlaku (cek sebelum berangkat)
• Pneumonia (PCV): dianjurkan untuk lansia

KONDISI YANG PERLU PERHATIAN KHUSUS:
• Asma: bawa inhaler lebih dari satu, debu padang pasir bisa memicu serangan
• Diabetes: bawa snack cadangan, monitor gula darah, jaga hidrasi
• Hipertensi / Jantung: konsultasi dokter sebelum berangkat, bawa obat rutin cukup
• Lansia: pertimbangkan kursi roda untuk tawaf dan sa'i`,
		},
	},

	// =========================================================
	// INFORMASI PRAKTIS
	// =========================================================
	{
		Triggers: []string{"visa umrah", "syarat umrah", "dokumen umrah", "biaya umrah", "daftar umrah", "persyaratan umrah"},
		Entry: Entry{
			Topic: "Visa & Persyaratan Umrah",
			Facts: `PERSYARATAN DAN PROSEDUR UMRAH UNTUK WARGA NEGARA INDONESIA:

DOKUMEN YANG DIPERLUKAN:
1. Paspor: berlaku minimal 6 bulan sejak tanggal keberangkatan
2. Visa Umrah: diurus melalui travel agen resmi berizin Kemenag
3. Vaksin Meningitis: sertifikat ICV (International Certificate of Vaccination) wajib
4. Buku nikah (untuk wanita yang berangkat bersama suami/mahram)
5. Akta lahir / KK (untuk mahram yang bukan suami)
6. Pas foto: sesuai ketentuan paspor Arab Saudi

MAHRAM UNTUK WANITA:
• Wanita di bawah 45 tahun: wajib berangkat bersama mahram
• Wanita 45 tahun ke atas: boleh bergabung dalam rombongan resmi tanpa mahram pribadi (mahram kolektif)
• Mahram sah: suami, ayah, saudara laki-laki kandung, anak laki-laki dewasa, paman
• Aturan ini ditetapkan oleh pemerintah Arab Saudi, bukan hanya hukum fiqih

VISA UMRAH:
• Jenis: visa umrah single entry, biasanya 30 hari
• Pengurusan: melalui travel agent PPIU (Penyelenggara Perjalanan Ibadah Umrah) berizin Kemenag
• Biaya visa: sudah termasuk dalam paket umrah (kisaran SAR 300–600 sekitar Rp 1,2–2,4 juta)

BIAYA PAKET UMRAH (INDONESIA, ESTIMASI 2024):
• Paket promo (low season, non-Ramadan): Rp 20–35 juta/orang
• Paket reguler: Rp 35–50 juta/orang
• Paket Ramadan (biasa): Rp 40–60 juta/orang
• Paket 10 hari terakhir Ramadan: Rp 60–120 juta/orang
• Sudah termasuk: tiket PP, hotel, makan, visa, bimbingan mutawwif
• Belum termasuk: biaya kelebihan bagasi, pengeluaran pribadi, oleh-oleh

DURASI UMRAH PAKET STANDAR:
• 9–12 hari (umum)
• 15–17 hari (paket dengan Madinah penuh)

PENTING:
• Gunakan travel agen berizin resmi PPIU dari Kemenag RI
• Cek izin travel di: umrah.kemenag.go.id
• Hindari penipuan umrah murah dari travel tidak berizin`,
		},
	},
	{
		Triggers: []string{"waktu sholat makkah", "jadwal sholat makkah", "waktu sholat madinah", "adzan makkah", "jam makkah"},
		Entry: Entry{
			Topic: "Waktu Shalat & Jadwal di Makkah",
			Facts: `WAKTU SHALAT DI MAKKAH (ASA — Arabian Standard Time = UTC+3):

Makkah menggunakan Waktu Arab Saudi (ASA) = WIB + 4 jam, WITA + 3 jam, WIT + 2 jam.

WAKTU SHALAT (PERKIRAAN, BERVARIASI PER BULAN):
MUSIM PANAS (Juni–Agustus):
• Subuh: ±04.00 ASA
• Syuruq (matahari terbit): ±05.30 ASA
• Zuhur: ±12.30 ASA
• Ashar: ±15.45 ASA
• Maghrib: ±19.10 ASA
• Isya: ±20.30 ASA

MUSIM DINGIN (Desember–Februari):
• Subuh: ±05.30 ASA
• Syuruq: ±07.00 ASA
• Zuhur: ±12.10 ASA
• Ashar: ±15.00 ASA
• Maghrib: ±17.45 ASA
• Isya: ±19.15 ASA

TIPS WAKTU IBADAH:
• Shalat berjamaah di Masjidil Haram: jamaah mulai masuk 30–60 menit sebelum adzan (terutama Subuh & Maghrib)
• Tawaf terbaik: setelah Isya hingga sebelum Subuh (paling sepi dan sejuk)
• Pintu Masjidil Haram mulai ditutup/ramai pengamanan: 15 menit setelah iqamah
• Aplikasi jadwal shalat yang digunakan di Makkah: "Athan" atau "Muslim Pro" (pilih metode Makkah/Umm Al-Qura)

SHALAT SUNNAH RAWATIB:
• Sangat dianjurkan dijaga selama di Makkah dan Madinah
• Pahala berlipat-lipat

SHALAT JAMA' (bagi musafir):
• Jamaah umrah/haji berstatus musafir, boleh jama' dan qashar
• Qashar: shalat 4 rakaat dikerjakan 2 rakaat
• Jama': Zuhur+Ashar digabung atau Maghrib+Isya digabung`,
		},
	},
	{
		Triggers: []string{"tips umrah", "tips haji", "persiapan umrah", "persiapan haji", "saran umrah", "hal penting umrah"},
		Entry: Entry{
			Topic: "Tips & Persiapan Umrah",
			Facts: `TIPS PERSIAPAN DAN PELAKSANAAN UMRAH:

SEBELUM BERANGKAT:
1. Pahami rukun, wajib, dan tata cara umrah (minimal baca panduan atau ikut manasik)
2. Hafalkan doa-doa penting: talbiyah, doa melihat Ka'bah, doa tawaf, doa sa'i, doa zamzam
3. Latihan fisik: jalan kaki minimal 5 km/hari selama 1 bulan sebelum berangkat
4. Cek kesehatan: kunjungi dokter, lengkapi vaksin (meningitis wajib!)
5. Bawa obat-obatan pribadi yang cukup
6. Siapkan kain ihram pria yang berkualitas (cari yang tidak mudah melorot)
7. Sandal: pilih yang ringan, tidak licin, dan nyaman untuk jalan jauh
8. Download aplikasi berguna: Muslim Pro, Athan, Google Maps offline Makkah-Madinah

SAAT DI MAKKAH:
1. Utamakan ibadah di Masjidil Haram — setiap langkah ke masjid bernilai pahala
2. Manajemen energi: istirahat cukup, jangan langsung capai di hari pertama
3. Tawaf malam hari jauh lebih nyaman (pilih pukul 23.00–04.00 ASA)
4. Minum air Zamzam sebanyak-banyaknya dan berdoa
5. Tandai nomor pintu hotel Anda dan nomor gerbang Masjidil Haram terdekat dari hotel
6. Selalu bawa HP dan simpan nomor mutawwif/pembimbing
7. Jangan bawa barang berharga berlebihan ke masjid
8. Hormati aturan Saudi: tidak boleh foto di area tawaf yang terlalu dekat Ka'bah

ETIKA DI TANAH SUCI:
• Jaga lisan: perbanyak dzikir, kurangi obrolan tidak penting
• Jaga pandangan dan perilaku
• Tidak bertengkar, tidak memaksa, tidak mendorong saat tawaf
• Hormati petugas askar (keamanan masjid) — mereka membantu jamaah
• Berpakaian sopan di seluruh area Makkah dan Madinah (tidak hanya di dalam masjid)
• Foto: boleh di area sekitar masjid, tapi perhatikan privasi orang lain

PERLENGKAPAN YANG DIBAWA:
Pria: 2 set kain ihram, sandal, pakaian biasa 5–7 hari, jaket tipis (dalam masjid ber-AC dingin), obat-obatan
Wanita: pakaian syar'i lengkap, mukena tipis (untuk tambahan dalam masjid), sandal nyaman, korset perut (untuk jalan jauh)`,
		},
	},
	{
		Triggers: []string{"cuaca makkah", "iklim makkah", "musim umrah", "kapan umrah", "waktu terbaik umrah"},
		Entry: Entry{
			Topic: "Cuaca & Waktu Terbaik Umrah",
			Facts: `CUACA DAN IKLIM MAKKAH SEPANJANG TAHUN:

MUSIM PANAS (April–Oktober):
• Suhu siang: 38–48°C
• Kelembaban: 15–35%
• Risiko: heat stroke, dehidrasi
• Catatan: musim haji jatuh di bulan Dzulhijjah (bervariasi tiap tahun Masehi)

MUSIM DINGIN / LEBIH SEJUK (November–Maret):
• Suhu siang: 25–35°C
• Malam bisa 15–22°C (bisa terasa dingin, terutama saat angin)
• Kelembaban: lebih rendah
• Ini adalah waktu paling NYAMAN untuk umrah

WAKTU TERBAIK UNTUK UMRAH:
1. Ramadan (terutama 10 hari terakhir): paling berkah — pahala berlipat — namun paling padat dan mahal
2. Oktober–November (Syawal–Dzulqa'dah): sejuk, relatif sepi, harga lebih terjangkau
3. Januari–Februari: cukup sejuk, tapi perlu waspadai angin
4. Desember: baik, hotel lebih murah dari Ramadan

WAKTU YANG PERLU DIPERTIMBANGKAN:
• Musim haji (Dzulhijjah): sangat padat, sebagian hotel dialokasikan untuk jamaah haji, umrah terbatas
• Libur sekolah Saudi dan libur nasional Indonesia: lebih ramai dari biasanya
• Lebaran Idul Fitri dan Idul Adha: jamaah Indonesia sangat banyak

KONVERSI KALENDER HIJRIYAH:
• Tahun Hijriyah ±11 hari lebih pendek dari Masehi → bulan-bulan Ramadan, Dzulhijjah bergeser tiap tahun
• Selalu cek kalender hijriyah terbaru untuk merencanakan perjalanan`,
		},
	},
	{
		Triggers: []string{"mata uang", "riyal", "sar", "kurs riyal", "uang arab", "tukar uang"},
		Entry: Entry{
			Topic: "Mata Uang & Keuangan di Arab Saudi",
			Facts: `MATA UANG ARAB SAUDI:

RIYAL ARAB SAUDI (SAR):
• Kode: SAR (Saudi Arabian Riyal)
• Simbol: ﷼ atau SR
• Pecahan uang kertas: 1, 5, 10, 20, 50, 100, 200, 500 SAR
• Pecahan koin: 1, 5, 10, 25, 50 halalab (100 halala = 1 SAR)

KURS PERKIRAAN (per April 2025):
• 1 SAR ≈ Rp 4.300–4.500 (cek kurs terkini sebelum berangkat)
• 1 USD ≈ 3,75 SAR (kurs tetap relatif stabil)

CARA MENDAPATKAN RIYAL:
• Tukar di bank/money changer Indonesia sebelum berangkat (kurs lebih baik)
• ATM di Makkah/Madinah: sangat banyak, terima kartu Visa/Mastercard/GPN (biaya admin berlaku)
• Money changer di bandara Arab Saudi (kurs sedikit lebih buruk)
• Western Union dan Wise: untuk transfer uang ke keluarga yang sudah di sana

KARTU ATM / KREDIT:
• Kartu Visa dan Mastercard diterima hampir di semua toko besar dan hotel
• ATM tersedia di dalam mall, bandara, sekitar hotel
• Biaya transaksi ATM luar negeri: Rp 25.000–50.000/transaksi (cek bank Anda)
• Disarankan: bawa campuran uang tunai + kartu

TIPS KEUANGAN:
• Siapkan uang tunai SAR 100–200 untuk keperluan sehari-hari (makan, taksi, tip)
• Banyak toko pasar tradisional belum menerima kartu — tunai lebih aman
• Tip (baksheesh): tidak wajib tapi umum diberikan untuk petugas kebersihan, porter: SAR 2–5
• Budgeting umrah per hari di luar paket: SAR 50–150 (makan + transportasi + belanja ringan)`,
		},
	},
	{
		Triggers: []string{"komunikasi", "sim card", "kartu sim", "internet makkah", "wifi makkah", "telepon arab saudi"},
		Entry: Entry{
			Topic: "Komunikasi & SIM Card di Arab Saudi",
			Facts: `KOMUNIKASI SELAMA DI ARAB SAUDI:

PILIHAN KARTU SIM:
1. Zain Saudi: paket data kompetitif, banyak gerai di Makkah & Madinah, menerima paspor Indonesia
2. STC (Saudi Telecom Company): jaringan terluas, termasuk di Mina dan Arafah
3. Mobily: alternatif lain

CARA BELI SIM CARD:
• Gerai di bandara King Abdulaziz Jeddah (24 jam saat penerbangan masuk)
• Minimarket (Al-Othaim, Danube, Tamimi) sekitar hotel
• Mall Abraj Al-Bait (Makkah) dan mal-mal di Madinah
• Butuh: paspor asli untuk registrasi (wajib)

HARGA PAKET DATA (PERKIRAAN):
• STC Tourist SIM: SAR 30–50, sudah termasuk data 5–20 GB, berlaku 30 hari
• Zain Tourist: SAR 25–45, paket serupa
• Cara isi ulang: di minimarket, gerai operator, atau app

WIFI DI MAKKAH & MADINAH:
• Hotel berbintang: WiFi gratis (kualitas bervariasi)
• Masjidil Haram: WiFi gratis tersedia ("Haram-Guest")
• Masjid Nabawi: WiFi gratis tersedia
• Kualitas WiFi saat puncak kepadatan: lambat karena jutaan pengguna

ROAMING:
• Pastikan cek paket roaming ke Arab Saudi dari provider Indonesia Anda
• Telkomsel, Indosat, XL memiliki paket roaming Arab Saudi
• Harga lebih mahal dari beli SIM lokal, tapi praktis (tidak perlu ganti nomor)

APLIKASI PENTING UNTUK DI-DOWNLOAD SEBELUM BERANGKAT:
• Google Maps (offline Makkah & Madinah)
• Muslim Pro / Athan (jadwal shalat + arah kiblat)
• Nusuk (aplikasi resmi Arab Saudi untuk jamaah)
• WhatsApp (tetap bisa digunakan dengan paket data lokal)
• Translate (untuk komunikasi dengan petugas Saudi)`,
		},
	},
}
