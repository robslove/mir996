export function getWebviewContent(url: string): string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Webview</title>
    <style>
        html, body {
            margin: 0;
            padding: 0;
            height: 100%;
            overflow: hidden;
        }
        iframe {
            width: 100%;
            height: 100%;
            border: none;
        }
    </style>
</head>
<body>
    <iframe src="${url}" frameborder="0"></iframe>
</body>
</html>`;
}

export function getColorsWebviewContent(): string {
	let colorsHtml = '';
    for (let i = 0; i < 216; i++) {
		const r = Math.floor(i / 36) * 51;
		const g = Math.floor((i % 36) / 6) * 51;
		const b = (i % 6) * 51;
        const hex = `#${r.toString(16).padStart(2, '0')}${g.toString(16).padStart(2, '0')}${b.toString(16).padStart(2, '0')}`.toUpperCase();
		const textColor = (r + g + b) / 3 > 128 ? '#000' : '#fff';
		colorsHtml += `
            <div class="color-box" style="background-color: ${hex};" onclick="copyColor('${hex}')" title="点击复制: ${hex}">
                <span class="color-number" style="color: ${textColor};">${hex}</span>
			</div>
		`;
	}

	return `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>颜色编码</title>
    <style>
        * {
            box-sizing: border-box;
        }
        body {
            margin: 0;
            padding: 20px;
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background-color: #1e1e1e;
        }
        .custom-panel {
            max-width: 1200px;
            margin: 0 auto 16px;
            padding: 12px;
            background: #2a2a2a;
            border-radius: 6px;
            display: grid;
            grid-template-columns: auto auto 1fr auto auto;
            gap: 8px;
            align-items: center;
        }
        .custom-panel input[type="color"] {
            width: 36px;
            height: 28px;
            padding: 0;
            border: none;
            background: transparent;
            cursor: pointer;
        }
        .custom-panel label {
            color: #ddd;
            font-size: 12px;
            letter-spacing: 0.2px;
        }
        .custom-panel input[type="text"] {
            width: 100%;
            padding: 6px 8px;
            border-radius: 4px;
            border: 1px solid #444;
            background: #1b1b1b;
            color: #eee;
        }
        .custom-panel button {
            padding: 6px 10px;
            border-radius: 4px;
            border: 1px solid #444;
            background: #3a3a3a;
            color: #eee;
            cursor: pointer;
        }
        .custom-panel button:hover {
            background: #4a4a4a;
        }
        .custom-palette {
            max-width: 1200px;
            margin: 0 auto 16px;
            display: grid;
            grid-template-columns: repeat(12, minmax(0, 1fr));
            gap: clamp(4px, 0.8vw, 8px);
        }
        .container {
            display: grid;
            grid-template-columns: repeat(12, minmax(0, 1fr));
            gap: clamp(4px, 0.8vw, 8px);
            max-width: 1200px;
            margin: 0 auto;
        }
        .color-box {
            width: 100%;
            aspect-ratio: 1 / 1;
            display: flex;
            align-items: center;
            justify-content: center;
            border-radius: 4px;
            cursor: pointer;
            transition: transform 0.1s, box-shadow 0.1s;
            position: relative;
            font-weight: bold;
            font-size: 12px;
            letter-spacing: 0.2px;
        }
        .color-box:hover {
            transform: scale(1.1);
            box-shadow: 0 0 10px rgba(255, 255, 255, 0.3);
            z-index: 10;
        }
        .color-number {
            user-select: none;
        }
        .notification {
            position: fixed;
            top: 20px;
            right: 20px;
            background-color: #4CAF50;
            color: white;
            padding: 12px 24px;
            border-radius: 4px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.3);
            opacity: 0;
            transform: translateY(-6px);
            transition: opacity 0.2s ease, transform 0.2s ease;
            pointer-events: none;
            z-index: 1000;
        }
        .notification.is-visible {
            opacity: 1;
            transform: translateY(0);
        }
    </style>
</head>
<body>
    <div class="custom-panel">
        <label for="custom-color">自定义颜色</label>
        <input id="custom-color-picker" type="color" value="#00AAFF" />
        <input id="custom-color" type="text" placeholder="#RRGGBB" />
        <button onclick="addCustomColor()">添加</button>
        <button onclick="copyCustomColor()">复制</button>
    </div>
    <div class="custom-palette" id="custom-palette"></div>
    <div class="container">
        ${colorsHtml}
    </div>
    <div class="notification" id="notification"></div>

    <script>
        function normalizeHex(value) {
            const hex = value.trim();
            const isHex = /^#([0-9a-fA-F]{6})$/.test(hex);
            if (isHex) {
                return hex.toUpperCase();
            }
            return '';
        }

        function getReadableTextColor(hex) {
            const r = parseInt(hex.slice(1, 3), 16);
            const g = parseInt(hex.slice(3, 5), 16);
            const b = parseInt(hex.slice(5, 7), 16);
            return (r + g + b) / 3 > 128 ? '#000' : '#fff';
        }

        function syncPickerToInput() {
            const picker = document.getElementById('custom-color-picker');
            const input = document.getElementById('custom-color');
            input.value = picker.value.toUpperCase();
        }

        function syncInputToPicker() {
            const picker = document.getElementById('custom-color-picker');
            const input = document.getElementById('custom-color');
            const hex = normalizeHex(input.value);
            if (hex) {
                picker.value = hex;
                input.value = hex;
            }
        }

        let notificationTimer = null;

        function showNotification(message, backgroundColor, textColor) {
            const notification = document.getElementById('notification');
            if (notificationTimer) {
                clearTimeout(notificationTimer);
            }
            notification.textContent = message;
            notification.style.backgroundColor = backgroundColor;
            notification.style.color = textColor;
            notification.classList.add('is-visible');
            notificationTimer = setTimeout(() => {
                notification.classList.remove('is-visible');
                notificationTimer = null;
            }, 2000);
        }

        async function copyColor(color) {
            let message = '';

            try {
                if (navigator.clipboard && navigator.clipboard.writeText) {
                    await navigator.clipboard.writeText(color);
                } else {
                    const textArea = document.createElement('textarea');
                    textArea.value = color;
                    textArea.style.position = 'fixed';
                    textArea.style.top = '-1000px';
                    textArea.style.opacity = '0';
                    document.body.appendChild(textArea);
                    textArea.focus();
                    textArea.select();
                    const succeeded = document.execCommand('copy');
                    document.body.removeChild(textArea);
                    if (!succeeded) {
                        throw new Error('execCommand copy failed');
                    }
                }

                message = '已复制: ' + color;
                showNotification(message, color, getReadableTextColor(color));
            } catch (err) {
                message = '复制失败，请手动复制: ' + color;
                showNotification(message, '#4CAF50', '#fff');
            }
        }

        function addCustomColor() {
            const input = document.getElementById('custom-color');
            const value = input.value;
            const hex = normalizeHex(value);
            if (!hex) {
                showNotification('颜色格式无效，请输入 #RRGGBB', '#4CAF50', '#fff');
                return;
            }

            const palette = document.getElementById('custom-palette');
            const textColor = '#fff';
            const item = document.createElement('div');
            item.className = 'color-box';
            item.style.backgroundColor = hex;
            item.title = '点击复制: ' + hex;
            item.onclick = () => copyColor(hex);
            item.innerHTML = '<span class="color-number" style="color: ' + textColor + ';">' + hex + '</span>';
            palette.prepend(item);
        }

        function copyCustomColor() {
            const input = document.getElementById('custom-color');
            const hex = normalizeHex(input.value);
            if (!hex) {
                showNotification('颜色格式无效，请输入 #RRGGBB', '#4CAF50', '#fff');
                return;
            }
            copyColor(hex);
        }

        document.addEventListener('DOMContentLoaded', () => {
            const picker = document.getElementById('custom-color-picker');
            const input = document.getElementById('custom-color');
            syncPickerToInput();
            picker.addEventListener('input', syncPickerToInput);
            input.addEventListener('input', syncInputToPicker);
        });
    </script>
</body>
</html>`;
}
