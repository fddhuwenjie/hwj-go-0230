const sampleForm = document.getElementById('sample-form');
const queryBtn = document.getElementById('query-btn');
const queryResults = document.getElementById('query-results');

sampleForm.addEventListener('submit', async (e) => {
  e.preventDefault();
  const form = e.target;
  const formData = new FormData(form);
  const payload = {
    sample_code: formData.get('sample_code'),
    name: formData.get('name'),
    degradation: formData.get('degradation')
  };
  const submitBtn = form.querySelector('button');
  submitBtn.disabled = true;
  try {
    const res = await fetch('/api/v1/samples', {
      method: 'POST',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify(payload)
    });
    if (!res.ok) throw new Error(await res.text());
    form.reset();
    alert('创建成功');
  } catch (err) {
    alert('创建失败: ' + err.message);
  } finally {
    submitBtn.disabled = false;
  }
});

queryBtn.addEventListener('click', async () => {
  queryBtn.disabled = true;
  queryResults.innerHTML = '加载中...';
  try {
    const res = await fetch('/api/v1/queries/low-qc-in-pools?limit=50&offset=0');
    if (!res.ok) throw new Error(await res.text());
    const data = await res.json();
    if (!data.items || data.items.length === 0) {
      queryResults.innerHTML = '<p>暂无数据</p>';
      return;
    }
    let html = '<table><tr><th>文库编码</th><th>样本编码</th><th>浓度</th><th>混合池编码</th></tr>';
    data.items.forEach(item => {
      html += `<tr><td>${item.library_code}</td><td>${item.sample_code}</td><td>${item.concentration}</td><td>${item.pool_code}</td></tr>`;
    });
    html += '</table>';
    queryResults.innerHTML = html;
  } catch (err) {
    queryResults.innerHTML = '<p>错误: ' + err.message + '</p>';
  } finally {
    queryBtn.disabled = false;
  }
});
