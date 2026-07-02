export function formatBytes(bytes, decimals = 2) {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const dm = decimals < 0 ? 0 : decimals;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB', 'PB', 'EB', 'ZB', 'YB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(dm)) + ' ' + sizes[i];
}

export function formatDate(timestamp) {
    const date = new Date(timestamp);
    return date.toLocaleString('id-ID', {
        day: '2-digit',
        month: '2-digit',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
    });
}

export function truncateString(str, maxLength = 20) {
    if (!str) return '';
    if (str.length <= maxLength) return str;
    return str.slice(0, maxLength) + '...';
}

export function capitalizeFirst(str) {
    if (!str) return '';
    return str.charAt(0).toUpperCase() + str.slice(1);
}

export function isJsonString(str) {
    try {
        JSON.parse(str);
        return true;
    } catch (e) {
        return false;
    }
}

export function getStatusColor(status) {
    const colors = {
        running: 'text-green-400',
        stopped: 'text-red-400',
        starting: 'text-yellow-400',
        stopping: 'text-orange-400',
        error: 'text-red-600',
        unknown: 'text-gray-400',
    };
    return colors[status] || colors.unknown;
}

export function getStatusText(status) {
    const texts = {
        running: 'Berjalan',
        stopped: 'Berhenti',
        starting: 'Memulai...',
        stopping: 'Menghentikan...',
        error: 'Error',
        unknown: 'Tidak Diketahui',
    };
    return texts[status] || texts.unknown;
}