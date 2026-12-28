import favicon from '../../public/assets/img/favicon.svg';

test('action status badges use the registered plugin favicon', async () => {
  const view = document.createElement('div');
  view.id = 'repo-action-view';
  view.setAttribute('data-favicon', favicon);
  document.body.append(view);
  const {buildStatusFaviconSvg} = await import('../../../../web_src/js/modules/favicon-status.ts');
  const svg = buildStatusFaviconSvg('success');
  expect(svg).toContain('viewBox="0 0 200 200"');
  expect(svg).toContain('fill="#f6a400"');
  expect(svg).toContain('data-actions-status-name="success"');
  view.remove();
});
