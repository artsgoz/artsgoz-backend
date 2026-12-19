#!/usr/bin/env node
/**
 * Converts official Faculty of Arts curriculum data from artsgoz-monorepo
 * (`libs/yellow-card-shared/src/data/curriculumData.ts`) into an idempotent
 * PostgreSQL seed file (`seeds/phase1_real_curricula.sql`).
 *
 * Usage:
 *   node scripts/generate_curriculum_seed.mjs [inputPath] [outputPath]
 */

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const backendRoot = path.resolve(__dirname, '..');

const defaultInput = path.resolve(
  backendRoot,
  '..',
  'artsgoz-monorepo',
  'libs',
  'yellow-card-shared',
  'src',
  'data',
  'curriculumData.ts',
);
const defaultOutput = path.resolve(
  backendRoot,
  'seeds',
  'phase1_real_curricula.sql',
);

const inputPath = process.argv[2] ? path.resolve(process.argv[2]) : defaultInput;
const outputPath = process.argv[3] ? path.resolve(process.argv[3]) : defaultOutput;

const DEPARTMENT_META = {
  thai: { name: 'ภาควิชาภาษาไทย', section: 'EAST' },
  english: { name: 'ภาควิชาภาษาอังกฤษ', section: 'WEST' },
  history: { name: 'ภาควิชาประวัติศาสตร์', section: 'GENERAL' },
  geography: { name: 'ภาควิชาภูมิศาสตร์', section: 'GENERAL' },
  information_studies: { name: 'ภาควิชาบรรณารักษศาสตร์ (สารสนเทศศึกษา)', section: 'GENERAL' },
  philosophy: { name: 'ภาควิชาปรัชญา', section: 'GENERAL' },
  dramatic_arts: { name: 'ภาควิชาศิลปการละคร', section: 'GENERAL' },
  south_asian_languages: { name: 'สาขาวิชาภาษาเอเชียใต้', section: 'EAST' },
  chinese: { name: 'สาขาวิชาภาษาจีน', section: 'EAST' },
  japanese: { name: 'สาขาวิชาภาษาญี่ปุ่น', section: 'EAST' },
  korean: { name: 'สาขาวิชาภาษาเกาหลี', section: 'EAST' },
  french: { name: 'สาขาวิชาภาษาฝรั่งเศส', section: 'WEST' },
  german: { name: 'สาขาวิชาภาษาเยอรมัน', section: 'WEST' },
  spanish: { name: 'สาขาวิชาภาษาสเปน', section: 'WEST' },
  italian: { name: 'สาขาวิชาภาษาอิตาเลียน', section: 'WEST' },
  russian: { name: 'สาขาวิชาภาษารัสเซีย', section: 'WEST' },
  world_literature: { name: 'สาขาวิชาวรรณกรรมโลกและการเขียนเชิงสร้างสรรค์', section: 'WEST' },
  language_technology: { name: 'สาขาวิชาเทคโนโลยีภาษาและสารสนเทศ', section: 'OTHERS' },
  vietnamese: { name: 'สาขาวิชาภาษาเวียดนาม', section: 'EAST' },
  arabic: { name: 'สาขาวิชาภาษาอาหรับ', section: 'EAST' },
  portuguese: { name: 'สาขาวิชาภาษาโปรตุเกส', section: 'WEST' },
  linguistics: { name: 'ภาควิชาภาษาศาสตร์', section: 'GENERAL' },
  comparative_literature: { name: 'ภาควิชาวรรณคดีเปรียบเทียบ', section: 'WEST' },
  khmer: { name: 'สาขาวิชาภาษาเขมร', section: 'EAST' },
  editorial_studies: { name: 'สาขาวิชาบรรณาธิการศึกษา', section: 'OTHERS' },
};

// Baseline Faculty of Arts Basic & GenEd courses (aligned with frontend subjectGenerator.ts)
const BASIC_ARTS_BASELINE = [
  { code: '2200101', name: 'อารยธรรมมนุษย์', credits: 3, semester: 1, group: 'planner.groups.basic.g1' },
  { code: '2200105', name: 'การใช้เหตุผล', credits: 3, semester: 1, group: 'planner.groups.basic.g1' },
  { code: '2200110', name: 'สารสนเทศเพื่อการศึกษาค้นคว้า', credits: 3, semester: 2, group: 'planner.groups.basic.g1' },
  { code: '2202111', name: 'ภาษาอังกฤษ 1 (English I)', credits: 3, semester: 1, group: 'planner.groups.basic.g1' },
  { code: '2202112', name: 'ภาษาอังกฤษ 2 (English II)', credits: 3, semester: 2, group: 'planner.groups.basic.g1' },
  { code: '2201101', name: 'ภาษาไทยเพื่อการสื่อสาร', credits: 3, semester: 1, group: 'planner.groups.basic.g1' },
  { code: '2204180', name: 'อารยธรรมตะวันออก', credits: 3, semester: 2, group: 'planner.groups.basic.g1' },
];

const GENED_BASELINE = [
  { code: '5500111', name: 'ภาษาอังกฤษพื้นฐาน 1', credits: 3, semester: 1, group: 'planner.groups.general.g1' },
  { code: '2200181', name: 'การใช้เหตุผลและการคิดวิเคราะห์', credits: 3, semester: 2, group: 'planner.groups.general.g1' },
  { code: '2200234', name: 'การอ่านเชิงวิเคราะห์', credits: 3, semester: 3, group: 'planner.groups.general.g1' },
  { code: '0201101', name: 'ศึกษาทั่วไปเพื่อการพัฒนามนุษย์ (GenEd)', credits: 3, semester: 1, group: 'planner.groups.general.g1' },
];

function sqlStr(val) {
  return `'${String(val ?? '').replace(/'/g, "''")}'`;
}

function cleanCourseName(raw) {
  return String(raw ?? '')
    .trim()
    .replace(/^(?:ว\)>|ว\)|กว\))\s*/, '')
    .replace(/^ก(การ|กวีนิพนธ์|วรรณคดี)/, '$1')
    .replace(/^ว(วิวัฒนาการ)/, '$1')
    .replace(/^แนามวิทยา/, 'นามวิทยา')
    .replace(/^แนบบเรียน/, 'แบบเรียน')
    .replace(/^กวทากยสัมพันธ์/, 'วากยสัมพันธ์')
    .replace(/\s*\d+\s*(?:\(\d+-\d+-\d+\)|หน่วยกิต)\s*$/, '')
    .replace(/\s{2,}/g, ' ')
    .trim();
}

function parseRevisionYear(revision) {
  const match = String(revision || '').match(/(25\d{2})/);
  return match ? match[1] : '2566';
}

function parseTotalCredits(totalCredits, fallback = 129) {
  const match = String(totalCredits || '').match(/(\d+)/);
  return match ? Number.parseInt(match[1], 10) : fallback;
}

function mapMajorGroup(rawGroup) {
  const g = String(rawGroup || '');
  if (g.includes('1.') || (g.includes('พื้นฐาน') && g.includes('บังคับ'))) {
    return { sectionType: 'SPECIFIC_REQUIREMENT', groupKey: 'major-compulsory' };
  }
  if (g.includes('2.') || g.includes('ข้อกำหนดเฉพาะ')) {
    return { sectionType: 'SPECIFIC_REQUIREMENT', groupKey: 'major-specified' };
  }
  if (g.includes('3.') || g.includes('เชี่ยวชาญ')) {
    return { sectionType: 'SPECIALIZED', groupKey: 'major-specialized' };
  }
  if (g.includes('บังคับเลือก')) {
    return { sectionType: 'SPECIFIC_REQUIREMENT', groupKey: 'major-required-elective' };
  }
  return { sectionType: 'SPECIALIZED', groupKey: 'major-elective' };
}

function mapMinorGroup(rawGroup) {
  const g = String(rawGroup || '').trim();
  if (g === 'วิชาบังคับ') return 'minor-compulsory';
  if (g === 'วิชาบังคับเลือก') return 'minor-required-elective';
  return 'minor-elective';
}

function main() {
  const src = fs.readFileSync(inputPath, 'utf8');
  const majorMatch = src.match(/export const MAJOR_CURRICULUMS[^=]*=\s*(\{[\s\S]*?\n\});/);
  const minorMatch = src.match(/export const MINOR_CURRICULUMS[^=]*=\s*(\{[\s\S]*?\n\});/);
  if (!majorMatch || !minorMatch) {
    throw new Error('Could not parse MAJOR_CURRICULUMS or MINOR_CURRICULUMS from ' + inputPath);
  }

  const majors = JSON.parse(majorMatch[1]);
  const minors = JSON.parse(minorMatch[1]);

  const lines = [];
  lines.push('-- Auto-generated by scripts/generate_curriculum_seed.mjs');
  lines.push('-- Source: artsgoz-monorepo/libs/yellow-card-shared/src/data/curriculumData.ts');
  lines.push('-- Official Faculty of Arts, Chulalongkorn University curricula (18 Majors x 2 Tracks + 24 Minors).');
  lines.push('-- Idempotent: safe to run multiple times (executed inside a transaction by cmd/seed).');
  lines.push('');

  // 1. Ensure all 25 departments/programs exist
  lines.push('-- ============================================================================');
  lines.push('-- 1. DEPARTMENTS & PROGRAMS (25 official major/minor units)');
  lines.push('-- ============================================================================');
  const allDeptCodes = new Set([...Object.keys(majors), ...Object.keys(minors)]);
  for (const code of allDeptCodes) {
    const meta = DEPARTMENT_META[code] || {
      name: (majors[code]?.nameTh || minors[code]?.nameTh || code).trim(),
      section: 'OTHERS',
    };
    lines.push(
      `INSERT INTO departments (code, name, section, website, facebook_url, phone) VALUES (${sqlStr(code)}, ${sqlStr(meta.name)}, ${sqlStr(meta.section)}, 'https://www.arts.chula.ac.th', '', '') ON CONFLICT DO NOTHING;`,
    );
  }
  lines.push('');

  // 2. Collect all unique courses across Majors, Minors, and Basic/GenEd baselines
  const courseMap = new Map(); // code -> { code, name, credits, deptCode }
  const upsertCourseEntry = (codeRaw, nameRaw, creditsRaw, deptCode, preferOverwrite = false) => {
    const code = String(codeRaw || '').trim();
    if (!code || code.length > 20) return;
    const name = cleanCourseName(nameRaw);
    if (!name) return;
    const credits = Number(creditsRaw) > 0 ? Number(creditsRaw) : 3;
    if (!courseMap.has(code) || preferOverwrite) {
      courseMap.set(code, { code, name, credits, deptCode });
    }
  };

  for (const [majorCode, info] of Object.entries(majors)) {
    for (const c of info.courses || []) {
      upsertCourseEntry(c.code, c.nameTh || c.nameEn, c.credits, majorCode, false);
    }
  }
  for (const [minorCode, info] of Object.entries(minors)) {
    for (const c of info.courses || []) {
      upsertCourseEntry(c.code, c.nameTh || c.nameEn, c.credits, minorCode, false);
    }
  }
  for (const b of BASIC_ARTS_BASELINE) {
    upsertCourseEntry(b.code, b.name, b.credits, null, false);
  }
  for (const g of GENED_BASELINE) {
    upsertCourseEntry(g.code, g.name, g.credits, null, false);
  }

  lines.push('-- ============================================================================');
  lines.push(`-- 2. STANDARD COURSES (${courseMap.size} unique official & baseline courses)`);
  lines.push('-- ============================================================================');
  for (const c of courseMap.values()) {
    const deptExpr = c.deptCode
      ? `(SELECT id FROM departments WHERE code = ${sqlStr(c.deptCode)})`
      : 'NULL';
    lines.push(
      `INSERT INTO courses (course_code, name, credit_count, department_id, is_custom) VALUES (${sqlStr(c.code)}, ${sqlStr(c.name)}, ${c.credits}, ${deptExpr}, FALSE) ON CONFLICT (course_code) WHERE is_custom = FALSE DO UPDATE SET name = EXCLUDED.name, credit_count = EXCLUDED.credit_count, department_id = COALESCE(courses.department_id, EXCLUDED.department_id), updated_at = NOW();`,
    );
  }
  lines.push('');

  // 3. Curricula + Section Curricula + Section Courses
  lines.push('-- ============================================================================');
  lines.push(`-- 3. MAJOR CURRICULA (${Object.keys(majors).length} majors x 2 tracks = ${Object.keys(majors).length * 2} curricula)`);
  lines.push('-- ============================================================================');

  let sectionCount = 0;
  let mappingCount = 0;

  for (const [majorCode, info] of Object.entries(majors)) {
    const activeYear = parseRevisionYear(info.revision);
    const dueYear = String(Number.parseInt(activeYear, 10) + 4);
    const totalCredits = parseTotalCredits(info.totalCredits, 129);
    const bk = info.breakdown || {};
    const genEdCredits = Number(bk.generalEd) || 30;
    const basicCredits = Number(bk.basicArts) || 27;
    const specReqCredits = (Number(bk.majorCompulsory) || 18) + (Number(bk.majorSpecified) || 12);
    const specializedCredits = Number(bk.majorSpecialized) || 18;
    const minorCredits = Number(bk.minor) || 18;
    const freeCredits = Number(bk.freeElective) || 6;

    const tracks = [
      {
        code: `${majorCode}-${activeYear}-normal-major-minor`,
        name: `หลักสูตร${info.nameTh} ปี ${activeYear} โครงการปกติ เอก-โท`,
        trackType: 'MAJOR_MINOR',
        sections: [
          { type: 'GENERAL', title: 'หมวดวิชาศึกษาทั่วไป', credits: genEdCredits, order: 1 },
          { type: 'BASIC', title: 'หมวดวิชาพื้นฐานคณะ', credits: basicCredits, order: 2 },
          { type: 'SPECIFIC_REQUIREMENT', title: 'วิชาเอกบังคับและข้อกำหนดเฉพาะ', credits: specReqCredits, order: 3 },
          { type: 'SPECIALIZED', title: 'วิชาเอกเชี่ยวชาญและวิชาเอกเลือก', credits: specializedCredits, order: 4 },
          { type: 'MINOR', title: 'หมวดวิชาโท', credits: minorCredits, order: 5 },
          { type: 'FREE', title: 'หมวดวิชาเลือกเสรี', credits: freeCredits, order: 6 },
        ],
      },
      {
        code: `${majorCode}-${activeYear}-normal-single`,
        name: `หลักสูตร${info.nameTh} ปี ${activeYear} โครงการปกติ เอกเดี่ยว`,
        trackType: 'SINGLE_MAJOR',
        sections: [
          { type: 'GENERAL', title: 'หมวดวิชาศึกษาทั่วไป', credits: genEdCredits, order: 1 },
          { type: 'BASIC', title: 'หมวดวิชาพื้นฐานคณะ', credits: basicCredits, order: 2 },
          { type: 'SPECIFIC_REQUIREMENT', title: 'วิชาเอกบังคับและข้อกำหนดเฉพาะ', credits: specReqCredits, order: 3 },
          { type: 'SPECIALIZED', title: 'วิชาเอกเชี่ยวชาญและวิชาเอกเลือก', credits: specializedCredits + minorCredits, order: 4 },
          { type: 'FREE', title: 'หมวดวิชาเลือกเสรี', credits: freeCredits, order: 5 },
        ],
      },
    ];

    for (const tr of tracks) {
      lines.push(
        `INSERT INTO curricula (code, name, department_id, degree, program_type, track_type, active_year, due_year, total_credits, is_active) VALUES (${sqlStr(tr.code)}, ${sqlStr(tr.name)}, (SELECT id FROM departments WHERE code = ${sqlStr(majorCode)}), 'UNDERGRADUATE', 'NORMAL', ${sqlStr(tr.trackType)}, ${sqlStr(activeYear)}, ${sqlStr(dueYear)}, ${totalCredits}, TRUE) ON CONFLICT (code) DO UPDATE SET name = EXCLUDED.name, department_id = EXCLUDED.department_id, total_credits = EXCLUDED.total_credits, active_year = EXCLUDED.active_year, due_year = EXCLUDED.due_year, is_active = TRUE, updated_at = NOW();`,
      );

      for (const sec of tr.sections) {
        sectionCount++;
        lines.push(
          `INSERT INTO section_curricula (curriculum_id, section_type, title, required_credits, sort_order) SELECT id, ${sqlStr(sec.type)}, ${sqlStr(sec.title)}, ${sec.credits}, ${sec.order} FROM curricula WHERE code = ${sqlStr(tr.code)} ON CONFLICT (curriculum_id, section_type) DO UPDATE SET title = EXCLUDED.title, required_credits = EXCLUDED.required_credits, sort_order = EXCLUDED.sort_order, updated_at = NOW();`,
        );
      }

      // Link baseline Basic Arts & GenEd courses
      const seenPerSection = new Set();
      const emitMapping = (sectionType, courseCode, semester, groupName) => {
        const cleanCode = String(courseCode || '').trim();
        if (!cleanCode || !courseMap.has(cleanCode)) return;
        const dedupeKey = `${sectionType}:${cleanCode}`;
        if (seenPerSection.has(dedupeKey)) return;
        seenPerSection.add(dedupeKey);
        mappingCount++;
        lines.push(
          `INSERT INTO section_courses (section_curriculum_id, course_id, recommended_semester, group_name) SELECT sc.id, c.id, ${semester}, ${sqlStr(groupName)} FROM section_curricula sc JOIN curricula cur ON cur.id = sc.curriculum_id JOIN courses c ON c.course_code = ${sqlStr(cleanCode)} AND c.is_custom = FALSE WHERE cur.code = ${sqlStr(tr.code)} AND sc.section_type = ${sqlStr(sectionType)} ON CONFLICT (section_curriculum_id, course_id) DO UPDATE SET recommended_semester = EXCLUDED.recommended_semester, group_name = EXCLUDED.group_name;`,
        );
      };

      for (const b of BASIC_ARTS_BASELINE) {
        emitMapping('BASIC', b.code, b.semester, b.group);
      }
      for (const g of GENED_BASELINE) {
        emitMapping('GENERAL', g.code, g.semester, g.group);
      }
      (info.courses || []).forEach((c, idx) => {
        const { sectionType, groupKey } = mapMajorGroup(c.group);
        const sem = 3 + (idx % 6);
        emitMapping(sectionType, c.code, sem, groupKey);
      });
    }
  }
  lines.push('');

  // 4. Minor Curricula (24 official minor catalogs)
  lines.push('-- ============================================================================');
  lines.push(`-- 4. MINOR CURRICULA (${Object.keys(minors).length} official minor catalogs)`);
  lines.push('-- ============================================================================');

  for (const [minorCode, info] of Object.entries(minors)) {
    const activeYear = parseRevisionYear(info.revision);
    const dueYear = String(Number.parseInt(activeYear, 10) + 4);
    const totalCredits = parseTotalCredits(info.totalCredits, 18);
    const code = `${minorCode}-${activeYear}-minor`;
    const name = `${info.nameTh} ปี ${activeYear}`;

    lines.push(
      `INSERT INTO curricula (code, name, department_id, degree, program_type, track_type, active_year, due_year, total_credits, is_active) VALUES (${sqlStr(code)}, ${sqlStr(name)}, (SELECT id FROM departments WHERE code = ${sqlStr(minorCode)}), 'UNDERGRADUATE', 'NORMAL', 'MINOR', ${sqlStr(activeYear)}, ${sqlStr(dueYear)}, ${totalCredits}, TRUE) ON CONFLICT (code) DO UPDATE SET name = EXCLUDED.name, department_id = EXCLUDED.department_id, total_credits = EXCLUDED.total_credits, active_year = EXCLUDED.active_year, due_year = EXCLUDED.due_year, is_active = TRUE, updated_at = NOW();`,
    );
    sectionCount++;
    lines.push(
      `INSERT INTO section_curricula (curriculum_id, section_type, title, required_credits, sort_order) SELECT id, 'MINOR', 'หมวดวิชาโท', ${totalCredits}, 1 FROM curricula WHERE code = ${sqlStr(code)} ON CONFLICT (curriculum_id, section_type) DO UPDATE SET title = EXCLUDED.title, required_credits = EXCLUDED.required_credits, sort_order = EXCLUDED.sort_order, updated_at = NOW();`,
    );

    const seenMinorCourses = new Set();
    (info.courses || []).forEach((c, idx) => {
      const cleanCode = String(c.code || '').trim();
      if (!cleanCode || !courseMap.has(cleanCode) || seenMinorCourses.has(cleanCode)) return;
      seenMinorCourses.add(cleanCode);
      mappingCount++;
      const groupKey = mapMinorGroup(c.group);
      const sem = 4 + (idx % 4);
      lines.push(
        `INSERT INTO section_courses (section_curriculum_id, course_id, recommended_semester, group_name) SELECT sc.id, c.id, ${sem}, ${sqlStr(groupKey)} FROM section_curricula sc JOIN curricula cur ON cur.id = sc.curriculum_id JOIN courses c ON c.course_code = ${sqlStr(cleanCode)} AND c.is_custom = FALSE WHERE cur.code = ${sqlStr(code)} AND sc.section_type = 'MINOR' ON CONFLICT (section_curriculum_id, course_id) DO UPDATE SET recommended_semester = EXCLUDED.recommended_semester, group_name = EXCLUDED.group_name;`,
      );
    });
  }

  lines.push('');

  fs.mkdirSync(path.dirname(outputPath), { recursive: true });
  fs.writeFileSync(outputPath, lines.join('\n'), 'utf8');

  console.log(
    JSON.stringify(
      {
        departments: allDeptCodes.size,
        courses: courseMap.size,
        majorCurricula: Object.keys(majors).length * 2,
        minorCurricula: Object.keys(minors).length,
        totalCurricula: Object.keys(majors).length * 2 + Object.keys(minors).length,
        sections: sectionCount,
        sectionCourseMappings: mappingCount,
        outputPath,
      },
      null,
      2,
    ),
  );
}

main();
