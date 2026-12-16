// 品牌标识：圆角方块 + 用户轮廓，与 favicon.svg 同形
function BrandMark({ size = 32 }: { size?: number }) {
  return (
    <svg
      className="brandMark"
      width={size}
      height={size}
      viewBox="0 0 32 32"
      role="img"
      aria-label="量潮账号"
    >
      <defs>
        <linearGradient id="brandMarkGradient" x1="0" y1="0" x2="32" y2="32" gradientUnits="userSpaceOnUse">
          <stop offset="0" stopColor="#6366f1" />
          <stop offset="1" stopColor="#4338ca" />
        </linearGradient>
      </defs>
      <rect width="32" height="32" rx="9" fill="url(#brandMarkGradient)" />
      <circle cx="16" cy="12.5" r="4.2" fill="none" stroke="#fff" strokeWidth="2" />
      <path
        d="M8 25c1.3-4.6 4.6-7 8-7s6.7 2.4 8 7"
        fill="none"
        stroke="#fff"
        strokeWidth="2"
        strokeLinecap="round"
      />
    </svg>
  )
}

export default BrandMark
