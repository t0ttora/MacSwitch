# MacSwitch

Aynı masadaki Windows ve Mac bilgisayarlar arasında **harici klavye ve fareyi tek tuşla paylaşmanı** sağlayan küçük bir araç.

- **Windows:** `MacSwitch.exe` — harici klavye/fareyi yakalar, Mac'e ağ üzerinden gönderir. Küçük bir kontrol penceresi ve sistem tepsisi simgesi vardır.
- **Mac:** `MacSwitch.app` (DMG içinde) — gelen olayları macOS'e gerçek klavye/fare olayı gibi enjekte eder; menü çubuğunda çalışır.
- Aynı yerel ağdaysa ek donanım, kablo, hesap veya abonelik gerekmez.
- Mac'in kendi klavyesi ve trackpad'i her zaman Mac'te çalışmaya devam eder.
- Trafik yalnızca yerel ağdadır; şifreleme yoktur. Güvenilmeyen ortak ağlarda kullanma.

## Video

[![MacSwitch tanıtım videosu](docs/media/poster.jpg)](docs/media/macswitch-demo.mp4)

▶ **[Tanıtım filmini izle (30 sn, 1080p MP4)](docs/media/macswitch-demo.mp4)**

Kısa önizleme:

![MacSwitch demo](docs/media/preview.gif)

Müzik: "Deliberate Thought" by Kevin MacLeod ([incompetech.com](https://incompetech.com)), [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) — ayrıntılar [docs/media/CREDITS.md](docs/media/CREDITS.md).

## Ekran görüntüleri

Mac menü çubuğu (gerçek ekran görüntüsü):

![MacSwitch Mac menü çubuğu](docs/screenshots/macos-menu.png)

## Kurulum

**İndirme:** [Son sürüm (Releases)](https://github.com/t0ttora/MacSwitch/releases/latest) — Mac için `MacSwitch.dmg`, Windows için `MacSwitch.exe`.

### Mac

1. `MacSwitch.dmg` dosyasını aç.
2. `MacSwitch.app`'i **Applications** klasörüne sürükle.
3. Applications içinden MacSwitch'i çalıştır. Menü çubuğunda karşılıklı oklar simgesi çıkar.
4. İlk açılışta:
   - **Erişilebilirlik:** "MacSwitch'in bu bilgisayarı kontrol etmesine izin ver" penceresi çıkarsa Sistem Ayarları'nı aç ve `Gizlilik ve Güvenlik > Erişilebilirlik` altında MacSwitch'i aç. Pencere çıkmazsa menüdeki `⚠︎ Erişilebilirlik izni gerekli — Ayarları Aç...` maddesini kullan.
   - **Yerel Ağ:** Windows'u bulmak için yerel ağ izni istenirse İzin Ver.

> Uygulamayı yeniden derlediysen veya değiştirdiysen macOS Erişilebilirlik iznini sıfırlayabilir; ilgili anahtarı kapatıp yeniden açman yeterli.

### Windows

1. `MacSwitch.exe` dosyasını çalıştır.
2. SmartScreen uyarısı çıkarsa `Daha fazla bilgi > Yine de çalıştır`.
3. UAC onayı ister; **Evet** de. Bu, kısayolun yönetici olarak açılan pencerelerde de çalışması için gerekir.
4. Windows Güvenlik Duvarı izin penceresi çıkarsa **Özel ağlar** için izin ver.
5. Karşına küçük bir **MacSwitch penceresi** çıkar. Pencereyi küçültebilirsin; kapatmak uygulamayı durdurur. Pencere ayrıca sistem tepsisine (sağ alttaki gizli simgeler alanına) simge ekler.
6. Yeni sürümü çalıştırdığında eski MacSwitch örneği otomatik kapatılır.

## Kullanım

1. İki bilgisayar da aynı ağdayken Windows'ta `MacSwitch.exe`, Mac'te `MacSwitch.app` açık olsun.
2. Mac menüsünde `Bağlı — Windows modu` yazana kadar bekle.
3. Windows'ta **Pause / Break** tuşuna bas (veya penceredeki `Mac'e Geç` düğmesine bas):
   - Harici klavye ve fare artık Mac'i kontrol eder.
   - Windows imleci ve klavyesi donar.
   - Mac menü çubuğunda `Mac` yazısı görünür.
4. Tekrar aynı tuşa bas veya penceredeki `Windows'a Dön` düğmesini kullan:
   - Harici klavye ve fare Windows'a döner.
   - Mac'te basılı kalmış tuşlar/fare düğmeleri otomatik bırakılır.

Mac emülasyonunda Windows tuşu normalde `Command`, `Alt` tuşu `Option` olarak eşlenir. Mac'in klavye düzeni Türkçe Q olduğu sürece harfler ve Türkçe karakterler doğru yazılır.

### Acil dönüş

Mac modunda bir sorun olur da Windows'a dönemezsen Mac'te menü çubuğundaki MacSwitch simgesinden `Windows'a Dön (yeniden bağlan)` maddesini seç. Bağlantı yenilenir ve Windows otomatik olarak Windows moduna döner.

## Windows penceresi

- **Durum:** `Windows modu — Mac bağlı (IP)`, `Mac modu — harici klavye/fare Mac'te` veya `Windows modu — Mac bağlı değil`.
- **Mac'e Geç / Windows'a Dön:** Elle mod değiştirme.
- **Kısayol — Değiştir:** Tıkla, ardından istediğin tuşa veya kombinasyona bas. Örnek: `F8`, `Ctrl + Alt + K`, `Shift + Space`. `Esc` iptal eder; 10 saniye içinde tuşa basılmazsa yakalama kendiliğinden iptal olur.
  - Tek bir normal tuş veya `Ctrl / Alt / Shift / Win + bir tuş` kaydedilebilir. Windows'un kendi kullandığı kombinasyonlar (ör. `Win+L`) reddedilir ve uyarı gösterilir.
  - **Fn tuşu Windows'a hiç iletilmez.** Fn, klavyenin kendi içinde çalışır; Windows yalnızca Fn ile birlikte basılan tuşun ürettiği gerçek tuşu görür (ör. Fn+1 → F1). Bu yüzden kısayol olarak Fn'i değil, Fn+tuşun ürettiği tuşu (ör. F1) veya başka bir tuşu/ kombinasyonu seç.
- **Klavye düzeni — Değiştir:** Mac modundayken sol taraftaki fiziksel değiştirici tuşların Mac'te ne anlama geleceğini seçer. Windows modunu etkilemez.

| Profil | Sol Ctrl | Sol Win | Sol Alt | Açıklama |
|---|---|---|---|---|
| **PC klavyesi** (varsayılan) | Control | Command | Option | Standart PC → Mac eşlemesi |
| **Mac düzeni** | Control | Option | Command | Boşluk'un yanındaki tuş Command olur (Mac klavyesi alışkanlığı) |
| **Ctrl = Cmd** | Command | Control | Option | Windows alışkanlığı: sol Ctrl Command olur |

Sağ taraftaki değiştiriciler bu profillerden etkilenmez.

- **Başlangıç — Aç/Kapat:** Görev Zamanlayıcı'da `MacSwitch` görevi oluşturur/kaldırır. Açıkken uygulama oturum açılışında yönetici olarak (UAC sormadan) ve küçültülmüş penceresiyle başlar.
- **Günlüğü Aç:** `%LOCALAPPDATA%\MacSwitch\macswitch.log`
- **Çıkış:** Uygulamayı durdurur; Mac bağlantısı koparsa Windows moduna döner.

Ayarlar `%APPDATA%\MacSwitch\config.json` içinde saklanır:

```json
{
  "hotkey": "custom",
  "hotkey_vk": 119,
  "hotkey_mods": 3,
  "layout": "pc",
  "tcp_port": 47321,
  "udp_port": 47321
}
```

`hotkey_mods` bitleri: `1 = Ctrl`, `2 = Alt`, `4 = Shift`, `8 = Win`. Eski `pause`, `scrolllock`, `f12`, `insert` değerleri de okunur.

## Mac menüsü

- **Bağlı / Windows aranıyor... / Bağlı değil** — anlık durum ve bağlı bilgisayarın adı/IP'si.
- **Erişilebilirlik izni** — izin yoksa uyarı ve Sistem Ayarları kısayolu.
- **Yeniden Bağlan / Windows'a Dön** — bağlantıyı tazele.
- **Windows IP'si Gir... / Otomatik Bul** — ağda yayın (broadcast) engelliyse Windows'un IP'sini elle gir (`192.168.1.25` veya `192.168.1.25:47321`).
- **Fare Hızı** — 0.5x ile 2.0x arası (varsayılan 0.75x).
- **Windows Tarzı Kaydırma** — fare tekerleği yönü Windows'taki gibi olsun (varsayılan açık).
- **Girişte Başlat** — uygulamayı giriş öğesi olarak ekler/çıkarır.
- **Günlüğü Aç** — `~/Library/Logs/MacSwitch.log`

## Ağ protokolü (özet)

- UDP `47321`: Mac `MACSWITCH/1 DISCOVER` yayını yapar; Windows `MACSWITCH/1 <bilgisayar-adı> <tcp-port>` ile cevap verir.
- TCP `47321`: Mac `MACSWITCH/1 HELLO Mac` gönderir; Windows `MACSWITCH/1 OK <bilgisayar-adı>` ile cevap verir. Ardından Windows'tan Mac'e küçük ikili olay paketleri akar:
  - `1` tuş (basıldı/bırakıldı, tarama kodu, genişletilmiş bayrak)
  - `2` fare hareketi (göreli dx, dy)
  - `3` fare düğmesi
  - `4` tekerlek (dikey/yatay)
  - `5` basılı her şeyi bırak
  - `6` mod (Mac aktif / Windows aktif)

## Sorun giderme

- **Mac "Windows aranıyor..." diyor:** İki bilgisayarın da aynı ağda olduğundan emin ol. Windows Güvenlik Duvarı'nda MacSwitch'e izin ver. Ağda istemci izolasyonu varsa (bazı misafir Wi-Fi'leri) otomatik keşif çalışmaz; Mac menüsünden Windows IP'sini elle gir. Gerekirse Windows'ta yönetici PowerShell'de:
  ```powershell
  netsh advfirewall firewall add rule name="MacSwitch TCP" dir=in action=allow protocol=TCP localport=47321
  netsh advfirewall firewall add rule name="MacSwitch UDP" dir=in action=allow protocol=UDP localport=47321
  ```
- **Mac'te `Bağlı` ama girdi Mac'e gelmiyor:** Sistem Ayarları > Gizlilik ve Güvenlik > Erişilebilirlik bölümünde MacSwitch açık mı? Uygulamayı taşıdıysan veya yeniden derlediysen izni kapatıp yeniden aç.
- **Kısayol çalışmıyor:** Kısayolun yalnızca Mac modu dışında değil, her iki modda da aynı fiziksel tuşlarla basıldığından emin ol. Başka bir uygulama aynı kombinasyonu kullanıyorsa Windows penceresinden farklı bir tuş/kombinasyon seç.
- **Fn tuşu:** Windows'a iletilmez; kısayol olarak kaydedilemez. Fn+tuşun ürettiği gerçek tuşu seç.
- **Ctrl/Alt/Command karışıyor:** Windows'taki MacSwitch penceresinde `Klavye düzeni` bölümünden `Mac düzeni` veya `Ctrl = Cmd` profilini dene.
- **Bağlantı kopuyor:** Windows günlüğü `%LOCALAPPDATA%\MacSwitch\macswitch.log`, Mac günlüğü `~/Library/Logs/MacSwitch.log`. 47321 portu başka bir uygulamada ise `%APPDATA%\MacSwitch\config.json` içindeki `tcp_port`/`udp_port` değerlerini değiştir (Mac'ta manuel IP:port gerekir).
- **Ctrl+Alt+Del:** Windows'un güvenli dikkat dizisi hiçbir kanca tarafından yakalanamaz ve Mac'e gönderilemez.
- **Mac'te parola alanları:** macOS "Secure Input" koruması sentetik klavye olaylarını bazı parola alanlarında engelleyebilir; o durumda Mac'in kendi klavyesini kullan.

## Kaynaktan derleme

Gereksinimler (Mac üzerinde): Xcode Command Line Tools, Go 1.23+ ve `rsrc`.

```bash
# İkonlar (Swift + sips/iconutil; Windows .ico için Pillow)
./scripts/build_icons.sh

# Mac uygulaması + DMG
./scripts/build_mac.sh
./scripts/build_dmg.sh

# Windows EXE (çapraz derleme)
go install github.com/akavel/rsrc@latest
./scripts/build_windows.sh
```

Çıktılar `dist/MacSwitch.dmg` ve `dist/MacSwitch.exe` altında oluşur.

## Proje yapısı

```
mac/Sources/        Swift menü çubuğu uygulaması
windows/            Go ile yazılmış Windows istemcisi/sunucusu
assets/             Uygulama ikonu (PNG, ICNS, ICO)
scripts/            İkon ve derleme betikleri
```

## Lisans

MIT — bkz. [LICENSE](LICENSE).
