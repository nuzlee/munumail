const ICON_CDN = 'https://cdn.jsdelivr.net/npm/@animateicons/vanilla/dist/cdn/lucide.js';
const FONT_CDN = 'https://fonts.googleapis.com/css2?family=Poppins:wght@400;500;600&display=swap';

const HOVER_SCRIPT = `<script>
document.addEventListener('mouseover',function(e){var h=e.target.closest('a,button,.brand,.badge,.foot');if(h&&!h.contains(e.relatedTarget))h.querySelectorAll('animate-icons').forEach(function(i){if(i.startAnimation)i.startAnimation()})});
document.addEventListener('mouseout',function(e){var h=e.target.closest('a,button,.brand,.badge,.foot');if(h&&!h.contains(e.relatedTarget))h.querySelectorAll('animate-icons').forEach(function(i){if(i.stopAnimation)i.stopAnimation()})});
</script>`;

function buildLayout({ title, brand, badge, heading, body, actionUrl, actionText, footer }) {
  return `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>${title}</title>
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link href="${FONT_CDN}" rel="stylesheet">
  <script src="${ICON_CDN}" defer></script>
  <style>
    * { box-sizing: border-box; }
    body { margin: 0; padding: 32px 16px; background: #F3F5FA; color: #161B33; font-family: 'Poppins', system-ui, -apple-system, sans-serif; font-size: 14px; line-height: 1.65; }
    animate-icons { display: inline-flex; align-items: center; justify-content: center; flex-shrink: 0; line-height: 0; }
    animate-icons svg { overflow: visible; display: block; }
    .card { max-width: 580px; margin: 0 auto; background: #FFFFFF; border: 1px solid #E4E8F2; border-radius: 18px; overflow: hidden; box-shadow: 0 10px 30px rgba(22, 27, 51, 0.06); }
    .hero { background: linear-gradient(135deg, #3A56F0 0%, #6366F1 100%); padding: 26px 32px; color: #FFFFFF; display: flex; align-items: center; justify-content: space-between; gap: 12px; }
    .brand { display: inline-flex; align-items: center; gap: 10px; font-weight: 600; font-size: 18px; letter-spacing: -0.01em; cursor: pointer; }
    .badge { display: inline-flex; align-items: center; gap: 6px; padding: 5px 12px; border-radius: 999px; background: rgba(255, 255, 255, 0.16); font-size: 12px; font-weight: 500; }
    .content { padding: 32px; }
    h1 { margin: 0 0 12px; font-size: 22px; font-weight: 600; color: #161B33; line-height: 1.35; }
    p { margin: 0 0 16px; color: #4A516D; }
    .cta-wrap { margin: 24px 0 8px; }
    .cta { display: inline-flex; align-items: center; gap: 8px; padding: 12px 22px; background: #3A56F0; color: #FFFFFF !important; text-decoration: none; border-radius: 10px; font-weight: 500; font-size: 14px; transition: background .15s, transform .15s; }
    .cta:hover { background: #2D46D6; transform: translateY(-1px); }
    .foot { padding: 18px 32px; background: #F8F9FD; border-top: 1px solid #E4E8F2; display: flex; align-items: center; justify-content: space-between; gap: 10px; font-size: 12px; color: #69708F; }
    .foot-note { display: inline-flex; align-items: center; gap: 6px; }
    @media (max-width: 520px) { .hero, .content, .foot { padding-left: 20px; padding-right: 20px; } .hero { flex-direction: column; align-items: flex-start; } }
  </style>
</head>
<body>
  <div class="card">
    <div class="hero">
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
      <div class="cta-wrap">
        <a class="cta" href="${actionUrl}">
          <span>${actionText}</span>
          <animate-icons name="arrow-right" size="16" color="#ffffff"></animate-icons>
        </a>
      </div>
    </div>
    <div class="foot">
      <span class="foot-note">
        <animate-icons name="shield-check" size="15" color="#3A56F0"></animate-icons>
        <span>${footer}</span>
      </span>
    </div>
  </div>
  ${HOVER_SCRIPT}
</body>
</html>
`;
}

const bladeLayout = buildLayout({
  title: "@yield('title', config('app.name', 'munumail'))",
  brand: "{{ config('app.name', 'munumail') }}",
  badge: "@yield('badge', 'Notification')",
  heading: "@yield('heading', 'Hello!')",
  body: "@yield('content')",
  actionUrl: "@yield('action_url', config('app.url', '#'))",
  actionText: "@yield('action_text', 'Open App')",
  footer: "@yield('footer', 'Sent via ' . config('app.name', 'munumail'))",
});

const htmlLayout = buildLayout({
  title: '{{title}}',
  brand: '{{app_name}}',
  badge: 'Notification',
  heading: '{{heading}}',
  body: '<p>{{message}}</p>',
  actionUrl: '{{action_url}}',
  actionText: '{{action_text}}',
  footer: 'Sent via {{app_name}}',
});

module.exports = { bladeLayout, htmlLayout };
