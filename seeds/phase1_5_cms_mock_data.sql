-- Phase 1.5 CMS Mock Data Seed for Home Banners, Calendar Events, and About GOZ Config (Idempotent)

-- ============================================================================
-- 1. HOME BANNERS
-- ============================================================================
INSERT INTO home_banners (
  id, title, subtitle, description, tag, cta_label,
  desktop_image_url, mobile_image_url, link_url, sort_order, is_active
) VALUES
  (
    'a1000000-0000-0000-0000-000000000001',
    'ยินดีต้อนรับสู่เว็บไซต์ ก.อศ. คณะอักษรศาสตร์ จุฬาฯ',
    'ศูนย์รวมข้อมูลและบริการสำหรับนิสิตอักษรศาสตร์',
    'ติดตามประกาศสำคัญ ข้อมูลอาจารย์ หลักสูตร การฝึกงาน แบบฟอร์มคำร้อง และชมรมทั้งหมดได้ในที่เดียว',
    'ประกาศสำคัญ',
    'ดูบริการนิสิต',
    'https://images.unsplash.com/photo-1523050854058-8df90110c9f1?q=80&w=1600&fit=crop',
    'https://images.unsplash.com/photo-1523050854058-8df90110c9f1?q=80&w=800&fit=crop',
    '/student-services',
    1, TRUE
  ),
  (
    'a1000000-0000-0000-0000-000000000002',
    'ระบบติดตามหน่วยกิตและวางแผนการเรียน (Academic Tracking)',
    'เช็กหน่วยกิตครบทุกหมวดวิชาเอก-วิชาโท แบบเรียลไทม์',
    'รองรับข้อมูลหลักสูตรจริงคณะอักษรศาสตร์ 60 หลักสูตร ช่วยวางแผนลงทะเบียนเรียนตั้งแต่ปี 1 ถึงปี 4',
    'ระบบใหม่',
    'เริ่มใช้งานเลย',
    'https://images.unsplash.com/photo-1456513080510-7bf3a84b82f8?q=80&w=1600&fit=crop',
    'https://images.unsplash.com/photo-1456513080510-7bf3a84b82f8?q=80&w=800&fit=crop',
    '/credit-tracking',
    2, TRUE
  ),
  (
    'a1000000-0000-0000-0000-000000000003',
    'เปิดรับสมัครฝึกงานและอ่านรีวิวจากรุ่นพี่อักษรฯ',
    'รวมตำแหน่งงานสายภาษา สื่อสาร แปล และธุรกิจระหว่างประเทศ',
    'ค้นหาตำแหน่งฝึกงานที่เปิดรับ บันทึกงานที่สนใจ และอ่านประสบการณ์จริงจากนิสิตอักษรศาสตร์',
    'ฝึกงาน',
    'ดูตำแหน่งฝึกงาน',
    'https://images.unsplash.com/photo-1521737604893-d14cc237f11d?q=80&w=1600&fit=crop',
    'https://images.unsplash.com/photo-1521737604893-d14cc237f11d?q=80&w=800&fit=crop',
    '/internships/open',
    3, TRUE
  )
ON CONFLICT (id) DO NOTHING;

-- ============================================================================
-- 2. CALENDAR EVENTS
-- ============================================================================
INSERT INTO calendar_events (
  id, title, title_en, event_date, start_time, end_time, location, tag, source, is_active
) VALUES
  (
    'a2000000-0000-0000-0000-000000000001',
    'วันเปิดลงทะเบียนเรียนเพิ่มเติม / ถอนรายวิชา',
    'Course Add/Drop Period Opens',
    CURRENT_DATE,
    '09:00', '16:00',
    'ระบบ CU-Reg ออนไลน์',
    'academic', 'manual', TRUE
  ),
  (
    'a2000000-0000-0000-0000-000000000002',
    'ประชุมคณะกรรมการนิสิตคณะอักษรศาสตร์ (ก.อศ.) ประจำเดือน',
    'Monthly Arts GOZ Committee Meeting',
    CURRENT_DATE + INTERVAL '2 days',
    '17:00', '19:00',
    'ห้องประชุม ก.อศ. อาคารมหาจักรีสิรินธร ชั้น 1',
    'meeting', 'manual', TRUE
  ),
  (
    'a2000000-0000-0000-0000-000000000003',
    'กิจกรรมเปิดบ้านชมรมคณะอักษรศาสตร์ (Arts Clubs Fair)',
    'Faculty of Arts Clubs Fair',
    CURRENT_DATE + INTERVAL '5 days',
    '10:00', '17:00',
    'ลานเทวาลัย คณะอักษรศาสตร์',
    'activity', 'manual', TRUE
  ),
  (
    'a2000000-0000-0000-0000-000000000004',
    'กำหนดส่งแบบฟอร์มขอหนังสือส่งตัวฝึกงานภาคฤดูร้อน',
    'Summer Internship Request Letter Deadline',
    CURRENT_DATE + INTERVAL '10 days',
    '08:30', '16:30',
    'ฝ่ายวิชาการ อาคารมหาจักรีสิรินธร ชั้น 1',
    'important', 'manual', TRUE
  ),
  (
    'a2000000-0000-0000-0000-000000000005',
    'เสวนาเปิดตัวหนังสืออักษรสาราประจำปีการศึกษา',
    'AksornSara Annual Magazine Launch Talk',
    CURRENT_DATE + INTERVAL '14 days',
    '13:30', '16:00',
    'ห้อง 304 อาคารมหาจักรีสิรินธร',
    'activity', 'manual', TRUE
  )
ON CONFLICT (id) DO NOTHING;

-- ============================================================================
-- 3. SITE CONFIGS (ABOUT GOZ & GOOGLE CALENDAR SYNC)
-- ============================================================================
INSERT INTO site_configs (key, value) VALUES
  (
    'about_goz',
    '{
      "academicYear": "2569",
      "title": "คณะกรรมการนิสิตคณะอักษรศาสตร์ (ก.อศ.)",
      "description": "องค์กรตัวแทนนิสิตคณะอักษรศาสตร์ จุฬาลงกรณ์มหาวิทยาลัย ที่มุ่งส่งเสริมสวัสดิภาพ สิทธิ กิจกรรมนิสิต และการเข้าถึงข้อมูลวิชาการอย่างโปร่งใส",
      "visionPoints": [
        "เป็นพื้นที่กลางที่เข้าถึงง่ายและเป็นมิตรสำหรับนิสิตอักษรศาสตร์ทุกชั้นปี",
        "ยกระดับความโปร่งใสในการบริหารงบประมาณและกิจกรรมนิสิต",
        "เชื่อมโยงบริการวิชาการ การฝึกงาน และกิจกรรมชมรมให้อยู่ในระบบเดียว"
      ],
      "policyPoints": [
        "พัฒนาระบบดิจิทัลเพื่อลดขั้นตอนการค้นหาเอกสารและวางแผนหน่วยกิต",
        "เปิดรับข้อเสนอแนะและเรื่องร้องเรียนจากนิสิตพร้อมติดตามสถานะได้จริง",
        "สนับสนุนงบประมาณและพื้นที่กิจกรรมของชมรมภายในคณะอย่างทั่วถึง"
      ],
      "disbursementImageUrl": "",
      "downloads": [
        {
          "id": "dl-1",
          "name": "คู่มือการขออนุมัติโครงการและเบิกจ่ายงบประมาณ ก.อศ.",
          "desc": "ขั้นตอนและเอกสารที่ต้องใช้สำหรับชมรมและโครงการนิสิต",
          "format": "PDF",
          "url": "https://www.arts.chula.ac.th/forms/goz-budget-request.pdf"
        },
        {
          "id": "dl-2",
          "name": "แบบฟอร์มขอยืมสถานที่และอุปกรณ์คณะอักษรศาสตร์",
          "desc": "สำหรับจองห้องประชุม ลานกิจกรรม และอุปกรณ์โสตทัศนูปกรณ์",
          "format": "PDF",
          "url": "https://www.arts.chula.ac.th/forms/facility-booking.pdf"
        }
      ]
    }'::jsonb
  ),
  (
    'google_calendar_sync',
    '{
      "calendarId": "",
      "enabled": false,
      "lastSyncedAt": null
    }'::jsonb
  )
ON CONFLICT (key) DO NOTHING;
