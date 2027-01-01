/**
 * 通用单据打印：将完整 HTML 文档写入隐藏 iframe 后调用浏览器打印。
 *
 * 通过 @page { size: A4; margin: 0 } 去除浏览器默认的页眉（时间/标题）与页脚（URL/页码），
 * 由文档内部 .doc 负责 A4 边距、自定义页眉、正文排版与页脚。
 */

const DOC_CSS = `
@page { size: A4; margin: 0; }
* { box-sizing: border-box; }
html, body {
  margin: 0;
  padding: 0;
  background: #ffffff;
  color: #0f172a;
  font-family: -apple-system, BlinkMacSystemFont, 'PingFang SC', 'Microsoft YaHei', 'Noto Sans CJK SC', sans-serif;
  font-size: 12px;
  line-height: 1.5;
  -webkit-print-color-adjust: exact;
  print-color-adjust: exact;
}
.doc {
  width: 210mm;
  min-height: 297mm;
  margin: 0 auto;
  padding: 16mm 14mm 14mm;
  display: flex;
  flex-direction: column;
}
.doc-body {
  flex: 1 0 auto;
}
/* 页眉：品牌 + 单据标题 + 单号徽章 */
.doc-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  padding-bottom: 12px;
  border-bottom: 2px solid #0f172a;
  margin-bottom: 14px;
}
.doc-brand {
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.16em;
  color: #2563eb;
  text-transform: uppercase;
  margin-bottom: 4px;
}
.doc-title {
  margin: 0;
  font-size: 22px;
  font-weight: 700;
  letter-spacing: 0.22em;
  color: #0f172a;
}
.doc-meta {
  text-align: right;
  font-size: 11px;
  color: #475569;
  line-height: 1.65;
}
.doc-meta strong {
  color: #0f172a;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
}
/* 主信息区 */
.doc-info-wrap {
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  padding: 10px 14px;
  margin-bottom: 14px;
}
.doc-info {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}
.doc-info td {
  width: 50%;
  padding: 4px 6px;
  vertical-align: top;
  word-break: break-all;
  color: #334155;
}
.doc-info td .lbl {
  color: #64748b;
  display: inline-block;
  min-width: 64px;
}
.doc-info td .val {
  color: #0f172a;
  font-weight: 500;
}
/* 明细表 */
.doc-items {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
  margin-bottom: 12px;
}
.doc-items th,
.doc-items td {
  border: 1px solid #cbd5e1;
  padding: 7px 8px;
}
.doc-items th {
  background: #f1f5f9;
  color: #0f172a;
  font-weight: 600;
  white-space: nowrap;
  text-align: left;
}
.doc-items th.num,
.doc-items td.num {
  text-align: right;
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}
.doc-items tbody tr:nth-child(even) td {
  background: #fafcff;
}
/* 合计区 */
.doc-total {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  padding: 10px 14px;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  font-size: 12px;
  color: #334155;
}
.doc-total .upper strong {
  color: #0f172a;
  font-weight: 600;
}
.doc-total .amount {
  font-size: 16px;
  font-weight: 700;
  color: #0f172a;
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}
/* 备注 */
.doc-remark {
  margin-top: 10px;
  padding: 8px 12px;
  border-left: 3px solid #cbd5e1;
  background: #ffffff;
  color: #334155;
  font-size: 12px;
  word-break: break-all;
}
/* 签署栏 */
.doc-sign {
  margin-top: 32px;
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}
.doc-sign td {
  width: 25%;
  padding: 8px 10px 0 0;
  vertical-align: bottom;
  white-space: nowrap;
  color: #334155;
}
.doc-sign .sign-line {
  display: inline-block;
  width: 96px;
  border-bottom: 1px solid #94a3b8;
  margin-left: 4px;
  height: 16px;
}
/* 页脚：替代浏览器默认的 URL / 页码 */
.doc-footer {
  margin-top: auto;
  padding-top: 10px;
  border-top: 1px solid #e2e8f0;
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 10px;
  color: #64748b;
}
@media print {
  .doc {
    width: 100%;
    min-height: 297mm;
  }
}
`;

function escapeHtml(text: string): string {
  return text
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;');
}

/**
 * 打印一份完整 HTML 单据。
 * @param title 文档标题（同时作为浏览器打印任务名）
 * @param bodyHtml body 内的文档片段（使用 .doc-* 系列样式类）
 */
export function printHtml(title: string, bodyHtml: string): void {
  const iframe = document.createElement('iframe');
  iframe.setAttribute('aria-hidden', 'true');
  iframe.style.position = 'fixed';
  iframe.style.inset = 'auto 0 0 auto';
  iframe.style.width = '0';
  iframe.style.height = '0';
  iframe.style.border = '0';
  document.body.append(iframe);

  const cleanup = () => iframe.remove();
  const doc = iframe.contentDocument;
  if (!doc) {
    cleanup();
    return;
  }

  doc.open();
  doc.write(
    `<!DOCTYPE html><html><head><meta charset="utf-8"><title>${escapeHtml(title)}</title>` +
      `<style>${DOC_CSS}</style></head><body class="doc-print">${bodyHtml}</body></html>`,
  );
  doc.close();

  iframe.contentWindow?.addEventListener('afterprint', cleanup);
  window.setTimeout(cleanup, 60_000);
  window.setTimeout(() => {
    iframe.contentWindow?.focus();
    iframe.contentWindow?.print();
  }, 100);
}

export { escapeHtml };
