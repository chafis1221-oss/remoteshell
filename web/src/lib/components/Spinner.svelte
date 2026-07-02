<script>
    export let size = 'md'; // 'sm' | 'md' | 'lg'
    export let color = 'blue'; // 'blue' | 'white' | 'gray'
    
    const sizeMap = {
        sm: 'w-4 h-4 border-2',
        md: 'w-8 h-8 border-3',
        lg: 'w-12 h-12 border-4',
    };
    
    const colorMap = {
        blue: 'border-blue-500',
        white: 'border-white',
        gray: 'border-gray-400',
    };
</script>

<div class="inline-block {sizeMap[size]} {colorMap[color]} border-t-transparent rounded-full animate-spin" role="status">
    <span class="sr-only">Loading...</span>
</div>