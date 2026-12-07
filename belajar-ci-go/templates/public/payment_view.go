package public

// PaymentView merangkum data yang dibutuhkan halaman pembayaran untuk
// menampilkan (atau menyembunyikan) tombol bayar Snap.
type PaymentView struct {
	Enabled     bool
	SnapToken   string
	RedirectURL string
	ScriptURL   string
	ClientKey   string
	Production  bool
	Notice      string
}
