function renderEmailLayout(isBlade) {
  const title = isBlade ? "@yield('title', config('app.name', 'munumail'))" : 'Notifikasi Email';
  const brand = isBlade ? "{{ config('app.name', 'munumail') }}" : 'munumail';
  const badge = isBlade ? "@yield('badge', 'Notifikasi')" : 'Notifikasi';
  const heading = isBlade ? "@yield('heading', 'Selamat Datang!')" : 'Selamat Datang!';
  const body = isBlade
    ? "@yield('content')"
    : `<p style="margin:0 0 16px;color:#47506E;line-height:1.7">Ini adalah templat layout email moden yang dijana secara automatik oleh <strong>munumail</strong>. Anda boleh mengubah suai kandungan, warna, dan butang tindakan mengikut keperluan projek anda.</p>
          <div class="info-box">
            <animate-icons name="shield-check" size="18" color="#3A56F0"></animate-icons>
            <span>Dihantar dalam persekitaran pembangunan tempatan dengan fon Poppins &amp; AnimateIcons.</span>
          </div>`;
  const cta = isBlade
    ? `@hasSection('cta_url')
          <div style="margin:24px 0 8px">
            <a href="@yield('cta_url')" class="cta-btn">
              <span>@yield('cta_text', 'Buka Pautan')</span>
              <animate-icons name="arrow-right" size="16" color="#ffffff"></animate-icons>
            </a>
          </div>
          @endif`
    : `<div style="margin:24px 0 8px">
            <a href="#" class="cta-btn">
              <span>Teruskan</span>
              <animate-icons name="arrow-right" size="16" color="#ffffff"></animate-icons>
            </a>
          </div>`;
  const year = isBlade ? "{{ date('Y') }}" : String(new Date().getFullYear());

  return `<!doctype html>
<html lang="ms">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>${title}</title>
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link href="https://fonts.googleapis.com/css2?family=Poppins:wght@400;500;600;700&display=swap" rel="stylesheet">
  <script src="https://cdn.jsdelivr.net/npm/@animateicons/vanilla/dist/cdn/lucide.js" defer></script>
  <style>
    * { box-sizing: border-box; }
    body {
      margin: 0;
      padding: 32px 16px;
      background: #EEF1F7;
      color: #161B33;
      font-family: 'Poppins', system-ui, -apple-system, sans-serif;
      font-size: 14px;
      line-height: 1.65;
    }
    animate-icons {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      flex-shrink: 0;
      line-height: 0;
    }
    animate-icons svg {
      overflow: visible;
      display: block;
    }
    .wrap {
      max-width: 600px;
      margin: 0 auto;
    }
    .card {
      background: #FFFFFF;
      border: 1px solid #E1E5F0;
      border-radius: 18px;
      overflow: hidden;
      box-shadow: 0 10px 30px rgba(22, 27, 51, 0.06);
    }
    .header {
      padding: 24px 32px;
      background: linear-gradient(135deg, #3A56F0 0%, #5B73FF 100%);
      color: #FFFFFF;
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
    }
    .brand {
      display: inline-flex;
      align-items: center;
      gap: 10px;
      font-size: 18px;
      font-weight: 600;
      letter-spacing: -0.01em;
    }
    .badge {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      padding: 5px 12px;
      border-radius: 999px;
      background: rgba(255, 255, 255, 0.18);
      font-size: 12px;
      font-weight: 500;
    }
    .content {
      padding: 32px;
    }
    .content h1 {
      margin: 0 0 14px;
      font-size: 22px;
      font-weight: 600;
      color: #161B33;
      line-height: 1.35;
    }
    .info-box {
      display: flex;
      align-items: flex-start;
      gap: 10px;
      padding: 14px 16px;
      margin: 18px 0;
      background: #F4F6FC;
      border: 1px solid #E1E5F0;
      border-radius: 12px;
      color: #47506E;
      font-size: 13px;
    }
    .cta-btn {
      display: inline-flex;
      align-items: center;
      gap: 8px;
      padding: 12px 22px;
      border-radius: 10px;
      background: #3A56F0;
      color: #FFFFFF;
      text-decoration: none;
      font-weight: 500;
      font-size: 14px;
      transition: background 0.15s ease, transform 0.15s ease;
    }
    .cta-btn:hover {
      background: #2C45D6;
      transform: translateY(-1px);
    }
    .footer {
      padding: 20px 32px;
      border-top: 1px solid #E1E5F0;
      background: #FAFBFD;
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      color: #69708F;
      font-size: 12px;
    }
    .footer-note {
      display: inline-flex;
      align-items: center;
      gap: 6px;
    }
    @media (max-width: 520px) {
      .header, .content, .footer { padding-left: 20px; padding-right: 20px; }
      .header, .footer { flex-direction: column; align-items: flex-start; }
    }
  </style>
</head>
<body>
  <div class="wrap">
    <div class="card">
      <div class="header">
        <div class="brand">
          <animate-icons name="mail" size="22" color="#ffffff"></animate-icons>
          <span>${brand}</span>
        </div>
        <div class="badge">
          <animate-icons name="sparkles" size="14" color="#ffffff"></animate-icons>
          <span>${badge}</span>
        </div>
      </div>
      <div class="content">
        <h1>${heading}</h1>
        ${body}
        ${cta}
      </div>
      <div class="footer">
        <div class="footer-note">
          <animate-icons name="check-circle" size="14" color="#3A56F0"></animate-icons>
          <span>&copy; ${year} ${brand}</span>
        </div>
        <span>Email automatik &middot; Jangan balas</span>
      </div>
    </div>
  </div>
  <script>
    const sel = '.brand, .badge, .cta-btn, .info-box, .footer-note';
    document.addEventListener('mouseover', (e) => {
      const h = e.target.closest(sel);
      if (h && !h.contains(e.relatedTarget)) h.querySelectorAll('animate-icons').forEach((i) => i.startAnimation?.());
    });
    document.addEventListener('mouseout', (e) => {
      const h = e.target.closest(sel);
      if (h && !h.contains(e.relatedTarget)) h.querySelectorAll('animate-icons').forEach((i) => i.stopAnimation?.());
    });
  </script>
</body>
</html>
`;
}

module.exports = { renderEmailLayout };
