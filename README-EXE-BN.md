# AndroidPCBridge.exe v1.1.0 (Windows 11 + Android — NO Bluetooth!)

এটি একটি সরাসরি **Windows 11 `.exe` সফটওয়্যার** (64-bit native GUI)। Python, Node, Java বা .NET লাগবে না!

## কী কী ইনস্টল করতে হবে
- **ফোনে:** **কোনো অ্যাপ ইনস্টল করতে হবে না!** শুধু **USB Debugging** চালু করবেন (`scrcpy-server` কানেক্ট হলেই নিজে ফোনে পুশ ও আপডেট হয়)।
- **পিসিতে:** শুধু **`AndroidPCBridge.exe`** রাখুন। বাকি সব (`scrcpy` + `adb`, আর চাইলে **WhatsApp Desktop**) অ্যাপের ভেতরের **`Install scrcpy / WhatsApp`** বাটন নিজেই ইনস্টল করে নেবে।

## Step-by-Step সেটআপ (বাসায় বসে করুন)
1. **ফোনে Developer Options ও USB Debugging চালু করুন:**
   - **Settings → About phone → Build number** (Xiaomi হলে **MIUI/HyperOS version**) এ **৭ বার** ট্যাপ করুন।
   - **Settings → System / Additional settings → Developer options** এ যান।
   - **USB debugging** ON করুন। *(Xiaomi/Poco/Redmi হলে **USB debugging (Security settings)** ও ON করুন।)*
2. **পিসিতে `AndroidPCBridge.exe` চালু করুন:**
   - ফাইলটি একটি স্থায়ী ফোল্ডারে রাখুন (যেমন `C:\Tools\AndroidPCBridge\AndroidPCBridge.exe`) এবং ডাবল-ক্লিক করুন।
   - প্রথমবার Windows SmartScreen দেখালে **More info → Run anyway** চাপুন।
3. **`scrcpy` + `adb` (এবং চাইলে WhatsApp) ইনস্টল করুন:**
   - অ্যাপের ভেতরে **`Install scrcpy / WhatsApp`** বাটনে ক্লিক করুন — এটি অফিসিয়াল GitHub থেকে `scrcpy` + `adb` ডাউনলোড করে `tools\` ফোল্ডারে বসিয়ে দেবে।
   - হয়ে গেলে আবার একই বাটনে চাপলে **WhatsApp Desktop** ইনস্টলের অপশন দেবে (অথবা না করলেও Edge/Chrome `--app` দিয়ে WhatsApp Web Calling চলবে!)।
4. **ফোন প্রথমবার কানেক্ট করুন (USB একবার → এরপর Wi-Fi!):**
   - একই Wi-Fi রাউটারে ফোন ও পিসি কানেক্ট করুন।
   - **সবচেয়ে সহজ:** ১ বার USB কেবল লাগিয়ে ফোনের **"Allow USB debugging?"** পপ-আপে **Always allow → Allow** দিন, তারপর অ্যাপে **`Connect Phone Screen (Wi-Fi / USB)`** চাপুন। এটি নিজে Wi-Fi চালু করে IP সেভ করবে — এরপর কেবল খুলে ফেললেও হবে!
   - **কেবল ছাড়া (Android 11+):** ফোনে **Wireless debugging** ON → **Pair device with pairing code**, তারপর অ্যাপের **`Pair Wi-Fi (IP / Code)`** বাটনে IP:Port ও 6-digit কোড দিন।
5. **WhatsApp ও ১-ক্লিক ডেস্কটপ শর্টকাট:**
   - **`Open WhatsApp Calls (Desktop / Web App)`** চেপে QR কোড দিয়ে WhatsApp লিংক করুন।
   - **`Arrange Unified View (Phone + WA)`** চাপলে Phone Screen + WhatsApp + Bridge পাশাপাশি সেট হয়ে যাবে।
   - **`Create Desktop Shortcut`** চাপলে Desktop-এ **`Phone Connect`** শর্টকাট তৈরি হয়ে যাবে (প্রতিদিন ১ ক্লিকেই কানেক্ট!)।

## অটো-আপডেট (PC + Phone একসাথে)
- **ফোন সাইড:** ফোনে কোনো কাস্টম APK নেই, তাই প্রতিবার কানেক্ট করলে `scrcpy-server` **অটোমেটিক আপডেট** হয়।
- **পিসি সাইড (`v1.1.0`):** বিল্ট-ইন **`Check Update`** বাটন যোগ করা হয়েছে! `config.json`-এর `"updateUrl"`-এ আপনার GitHub Releases API লিংক (`https://api.github.com/repos/<owner>/<repo>/releases/latest`) অথবা `version.json`-এর লিংক বসিয়ে দিলে:
  - অ্যাপ চালু হলেই ব্যাকগ্রাউন্ডে নতুন ভার্সন চেক করবে
  - **`Check Update`** চাপলে নিজেই নতুন `.exe` ডাউনলোড করবে, SHA-256 যাচাই করবে, পুরোনো `.exe` বদলে (`.bak` ব্যাকআপ রেখে) **নিজেই রিস্টার্ট** হবে!
