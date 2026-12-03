import { writeFileSync } from 'fs';

// Conceptual ER diagram in Atzeni–Ceri–Paraboschi–Torlone notation, written as
// a draw.io file. It shows entities, identifiers and relationships, not the
// physical schema: derived columns and audit fields are left out. For every
// column and foreign key see er-diagram.md.
//
// Run: node generate-er.mjs → er-diagram.drawio

// ── Helpers ──────────────────────────────────────────────
let nextId = 100;
const id = () => `c${nextId++}`;
const esc = s => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

// ── Styles ───────────────────────────────────────────────
const S = {
  entity: 'rounded=0;whiteSpace=wrap;html=1;fillColor=#dae8fc;strokeColor=#6c8ebf;strokeWidth=2;fontSize=14;fontStyle=1;',
  rel: 'shape=rhombus;perimeter=rhombusPerimeter;whiteSpace=wrap;html=1;fillColor=#fff2cc;strokeColor=#d6b656;strokeWidth=1.5;fontSize=11;fontStyle=0;',
  attr: 'ellipse;whiteSpace=wrap;html=1;fillColor=#f5f5f5;strokeColor=#999999;strokeWidth=1;fontSize=9;',
  attrKey: 'ellipse;whiteSpace=wrap;html=1;fillColor=#f5f5f5;strokeColor=#999999;strokeWidth=1;fontSize=9;fontStyle=4;',
  line: 'edgeStyle=orthogonalEdgeStyle;rounded=1;orthogonalLoop=1;jettySize=auto;html=1;endArrow=none;strokeColor=#999999;strokeWidth=1.2;',
  lineIdent: 'edgeStyle=orthogonalEdgeStyle;rounded=1;orthogonalLoop=1;jettySize=auto;html=1;endArrow=none;startArrow=oval;startFill=1;startSize=6;strokeColor=#999999;strokeWidth=1.2;',
  relLine: 'edgeStyle=orthogonalEdgeStyle;rounded=1;orthogonalLoop=1;jettySize=40;jumpStyle=arc;html=1;endArrow=none;strokeWidth=1.5;strokeColor=#666666;',
  cardLabel: 'edgeLabel;html=1;align=center;verticalAlign=middle;resizable=0;points=[];fontSize=10;fontStyle=1;fontColor=#c0392b;labelBackgroundColor=#ffffff;',
  genArrow: 'edgeStyle=orthogonalEdgeStyle;rounded=1;orthogonalLoop=1;jettySize=auto;html=1;endArrow=block;endFill=1;endSize=14;strokeWidth=2;strokeColor=#666666;',
  genChild: 'rounded=0;whiteSpace=wrap;html=1;fillColor=#d5e8d4;strokeColor=#82b366;strokeWidth=2;fontSize=13;fontStyle=1;',
  sectionLabel: 'text;html=1;strokeColor=none;fillColor=none;align=left;verticalAlign=middle;whiteSpace=wrap;rounded=0;fontSize=18;fontColor=#aaaaaa;fontStyle=0;',
};

// ── Sizes ────────────────────────────────────────────────
const EW = 160; const EH = 50;
const DW = 110; const DH = 60;
const AW = 65;  const AH = 26;

// ── Layout ───────────────────────────────────────────────
// Staggered lanes: no two entities share an axis unless they are directly
// related, so a relationship line rarely runs through an unrelated box.
const layout = {
  // Users and households
  eSettings:    [200,  200],
  eUser:        [1000, 200],
  eNotif:       [1800, 200],
  eJoinReq:     [200,  700],
  eHousehold:   [1000, 700],
  eHSettings:   [1800, 700],
  eHMember:     [600,  1100],
  eProperty:    [1400, 1100],

  // Expenses and balance
  eCategory:    [200,  1700],
  eExpense:     [1000, 1700],
  eSplit:       [1800, 1700],
  eAlloc:       [2600, 1900],
  eSubcategory: [200,  2100],
  eProject:     [600,  2300],
  eSettlement:  [1800, 2300],
  eExpTpl:      [200,  2500],

  // Services
  eUtility:     [1000, 3000],
  ePriceChg:    [2600, 2800],
  eReading:     [1800, 2800],
  eRate:        [2600, 3200],
  eBill:        [1800, 3300],
  eInstallment: [2600, 3600],
  eComm:        [1800, 3800],
  eBillTpl:     [200,  3200],
  eMetered:     [800,  3500],
  eFixed:       [1200, 3500],
};

// ── Attributes: [entity, name, isIdentifier, side, order] ─
const attrs = [
  ['eUser', 'email', true, 'top', 0], ['eUser', 'name', false, 'top', 1], ['eUser', 'role', false, 'top', 2], ['eUser', 'is_active', false, 'top', 3],
  ['eSettings', 'language', false, 'top', 0], ['eSettings', 'currency', false, 'top', 1], ['eSettings', 'theme', false, 'top', 2],
  ['eNotif', 'type', false, 'top', 0], ['eNotif', 'title', false, 'top', 1], ['eNotif', 'is_read', false, 'top', 2],
  ['eHousehold', 'name', true, 'right', 0],
  ['eHMember', 'name', true, 'left', 0], ['eHMember', 'role', false, 'left', 1], ['eHMember', 'is_virtual', false, 'left', 2],
  ['eHSettings', 'split_mode', false, 'right', 0], ['eHSettings', 'default_split_type', false, 'right', 1],
  ['eJoinReq', 'status', false, 'left', 0], ['eJoinReq', 'resolved_at', false, 'left', 1],
  ['eProperty', 'name', true, 'right', 0], ['eProperty', 'address', false, 'right', 1], ['eProperty', 'type', false, 'right', 2], ['eProperty', 'is_current', false, 'right', 3],
  ['eCategory', 'name', true, 'left', 0], ['eCategory', 'slug', false, 'left', 1], ['eCategory', 'icon', false, 'left', 2], ['eCategory', 'color', false, 'left', 3],
  ['eSubcategory', 'name', true, 'left', 0], ['eSubcategory', 'slug', false, 'left', 1],
  ['eExpense', 'amount', false, 'top', 0], ['eExpense', 'date', false, 'top', 1], ['eExpense', 'description', false, 'top', 2], ['eExpense', 'is_split', false, 'top', 3], ['eExpense', 'is_long_term_debt', false, 'top', 4],
  ['eSplit', 'amount', false, 'top', 0], ['eSplit', 'settled_amount', false, 'top', 1],
  ['eAlloc', 'amount', false, 'right', 0], ['eAlloc', 'kind', false, 'right', 1],
  ['eSettlement', 'amount', false, 'right', 0], ['eSettlement', 'date', false, 'right', 1], ['eSettlement', 'payment_method', false, 'right', 2],
  ['eProject', 'name', true, 'bottom', 0], ['eProject', 'budget', false, 'bottom', 1], ['eProject', 'status', false, 'bottom', 2],
  ['eExpTpl', 'name', true, 'bottom', 0], ['eExpTpl', 'amount', false, 'bottom', 1],
  ['eUtility', 'type', false, 'left', 0], ['eUtility', 'provider', false, 'left', 1], ['eUtility', 'service_code', true, 'left', 2], ['eUtility', 'is_active', false, 'left', 3], ['eUtility', 'currency', false, 'left', 4],
  ['eReading', 'reading_date', true, 'top', 0], ['eReading', 'value', false, 'top', 1], ['eReading', 'source', false, 'top', 2],
  ['eBill', 'bill_number', true, 'left', 0], ['eBill', 'amount_total', false, 'left', 1], ['eBill', 'period_end', false, 'left', 2], ['eBill', 'reading_type', false, 'left', 3],
  ['eInstallment', 'number', true, 'right', 0], ['eInstallment', 'amount', false, 'right', 1], ['eInstallment', 'due_date', false, 'right', 2], ['eInstallment', 'is_paid', false, 'right', 3],
  ['eRate', 'effective_date', true, 'right', 0], ['eRate', 'rate_unit', false, 'right', 1],
  ['ePriceChg', 'effective_date', true, 'right', 0], ['ePriceChg', 'old_amount', false, 'right', 1], ['ePriceChg', 'new_amount', false, 'right', 2],
  ['eComm', 'type', false, 'right', 0], ['eComm', 'title', true, 'right', 1], ['eComm', 'is_important', false, 'right', 2],
  ['eBillTpl', 'name', true, 'left', 0], ['eBillTpl', 'provider', false, 'left', 1], ['eBillTpl', 'is_default', false, 'left', 2], ['eBillTpl', 'extraction_rules', false, 'left', 3],
  ['eMetered', 'power_capacity', false, 'bottom', 0], ['eMetered', 'allows_self_reading', false, 'bottom', 1],
  ['eFixed', 'recurring_amount', false, 'bottom', 0], ['eFixed', 'billing_unit', false, 'bottom', 1],
];

// ── Relationships: [id, label, entity1, card1, entity2, card2] ─
const rels = [
  // Users and households
  ['rHasSettings', 'has', 'eUser', '(1,1)', 'eSettings', '(1,1)'],
  ['rReceives', 'receives', 'eUser', '(0,N)', 'eNotif', '(1,1)'],
  ['rIs', 'is', 'eUser', '(0,1)', 'eHMember', '(0,1)'],
  ['rIncludes', 'includes', 'eHousehold', '(1,N)', 'eHMember', '(1,1)'],
  ['rOwns', 'owns', 'eHousehold', '(1,N)', 'eProperty', '(1,1)'],
  ['rConfigures', 'configures', 'eHousehold', '(0,1)', 'eHSettings', '(1,1)'],
  ['rAsks', 'asks', 'eUser', '(0,N)', 'eJoinReq', '(1,1)'],
  ['rToJoin', 'to join', 'eHousehold', '(0,N)', 'eJoinReq', '(1,1)'],
  ['rCreatesHome', 'creates', 'eUser', '(0,N)', 'eProperty', '(1,1)'],

  // Expenses and balance
  ['rDefines', 'defines', 'eUser', '(0,N)', 'eCategory', '(0,1)'],
  ['rHasSub', 'has', 'eCategory', '(0,N)', 'eSubcategory', '(1,1)'],
  ['rRecords', 'records', 'eUser', '(0,N)', 'eExpense', '(1,1)'],
  ['rLedger', 'ledger of', 'eHousehold', '(0,N)', 'eExpense', '(1,1)'],
  ['rHomeOf', 'home of', 'eProperty', '(0,N)', 'eExpense', '(0,1)'],
  ['rClassifies', 'classifies', 'eCategory', '(0,N)', 'eExpense', '(1,1)'],
  ['rRefines', 'refines', 'eSubcategory', '(0,N)', 'eExpense', '(0,1)'],
  ['rPaidBy', 'paid by', 'eHMember', '(0,N)', 'eExpense', '(1,1)'],
  ['rSplitInto', 'split into', 'eExpense', '(0,N)', 'eSplit', '(1,1)'],
  ['rShareOf', 'share of', 'eHMember', '(0,N)', 'eSplit', '(1,1)'],
  ['rSettledIn', 'settled in', 'eHousehold', '(0,N)', 'eSettlement', '(1,1)'],
  ['rFrom', 'from', 'eHMember', '(0,N)', 'eSettlement', '(1,1)'],
  ['rTo', 'to', 'eHMember', '(0,N)', 'eSettlement', '(1,1)'],
  ['rAllocates', 'allocates', 'eSettlement', '(1,N)', 'eAlloc', '(1,1)'],
  ['rCovers', 'covers', 'eSplit', '(0,N)', 'eAlloc', '(1,1)'],
  ['rRepays', 'repays', 'eExpense', '(0,N)', 'eSettlement', '(0,1)'],
  ['rCreatesProject', 'creates', 'eUser', '(0,N)', 'eProject', '(1,1)'],
  ['rSharedWith', 'shared with', 'eProject', '(0,N)', 'eUser', '(0,N)'],
  ['rForHome', 'for', 'eProperty', '(0,N)', 'eProject', '(0,1)'],
  ['rGroups', 'groups', 'eProject', '(0,N)', 'eExpense', '(0,1)'],
  ['rSaves', 'saves', 'eUser', '(0,N)', 'eExpTpl', '(1,1)'],
  ['rPrefills', 'prefills', 'eCategory', '(0,N)', 'eExpTpl', '(1,1)'],

  // Services
  ['rManages', 'manages', 'eUser', '(0,N)', 'eUtility', '(1,1)'],
  ['rServedBy', 'served by', 'eProperty', '(0,N)', 'eUtility', '(1,1)'],
  ['rDefaultCat', 'filed under', 'eCategory', '(0,N)', 'eUtility', '(0,1)'],
  ['rUsuallyPays', 'usually pays', 'eHMember', '(0,N)', 'eUtility', '(0,1)'],
  ['rRead', 'read', 'eUtility', '(0,N)', 'eReading', '(1,1)'],
  ['rBills', 'bills', 'eUtility', '(0,N)', 'eBill', '(1,1)'],
  ['rPriced', 'priced at', 'eUtility', '(0,N)', 'eRate', '(1,1)'],
  ['rChanges', 'changes', 'eUtility', '(0,N)', 'ePriceChg', '(1,1)'],
  ['rNotifies', 'notifies', 'eUtility', '(0,N)', 'eComm', '(1,1)'],
  ['rCheckedAgainst', 'checked against', 'eBill', '(0,1)', 'eReading', '(0,1)'],
  ['rPaidIn', 'paid in', 'eBill', '(1,N)', 'eInstallment', '(1,1)'],
  ['rGenerates', 'generates', 'eInstallment', '(0,1)', 'eExpense', '(0,1)'],
  ['rAnnounces', 'announces', 'eBill', '(0,N)', 'ePriceChg', '(0,1)'],
  ['rContains', 'contains', 'eBill', '(0,N)', 'eComm', '(0,1)'],
  ['rReadsBills', 'reads bills of', 'eProperty', '(0,N)', 'eBillTpl', '(1,1)'],
  ['rAuthors', 'authors', 'eUser', '(0,N)', 'eBillTpl', '(0,1)'],
];

// ── Cell builders ────────────────────────────────────────
function vertex(cellId, value, style, x, y, w, h) {
  return `<mxCell id="${cellId}" value="${esc(value)}" style="${style}" vertex="1" parent="1"><mxGeometry x="${x}" y="${y}" width="${w}" height="${h}" as="geometry"/></mxCell>`;
}

function edgeCell(cellId, src, tgt, style) {
  return `<mxCell id="${cellId}" value="" style="${style}" edge="1" source="${src}" target="${tgt}" parent="1"><mxGeometry relative="1" as="geometry"/></mxCell>`;
}

// Cardinality labels sit near their entity, on an opaque background.
function labelCell(parentEdgeId, text, posStr, offsetX, offsetY) {
  return `<mxCell id="${id()}" value="${esc(text)}" style="${S.cardLabel}" vertex="1" connectable="0" parent="${parentEdgeId}"><mxGeometry x="${posStr}" y="0" relative="1" as="geometry"><mxPoint x="${offsetX}" y="${offsetY}" as="offset"/></mxGeometry></mxCell>`;
}

// ── Assembly ─────────────────────────────────────────────
const cells = [];

// 1. Section labels
cells.push(vertex('sec1', 'USERS AND HOUSEHOLDS', S.sectionLabel, 100, 40, 400, 30));
cells.push(vertex('sec2', 'EXPENSES AND BALANCE', S.sectionLabel, 100, 1500, 400, 30));
cells.push(vertex('sec3', 'SERVICES', S.sectionLabel, 100, 2800, 400, 30));

// 2. Entities
const entDef = {
  eUser: 'USER', eSettings: 'USER_SETTINGS', eNotif: 'NOTIFICATION',
  eHousehold: 'HOUSEHOLD', eHMember: 'HOUSEHOLD_MEMBER', eHSettings: 'HOUSEHOLD_SETTINGS',
  eJoinReq: 'HOUSEHOLD_JOIN_REQUEST', eProperty: 'PROPERTY (HOME)',
  eCategory: 'CATEGORY', eSubcategory: 'SUBCATEGORY',
  eExpense: 'EXPENSE', eSplit: 'EXPENSE_SPLIT', eAlloc: 'SETTLEMENT_ALLOCATION',
  eSettlement: 'SETTLEMENT', eProject: 'PROJECT', eExpTpl: 'EXPENSE_TEMPLATE',
  eUtility: 'UTILITY (SERVICE)', eReading: 'METER_READING',
  eBill: 'BILL', eInstallment: 'BILL_INSTALLMENT', eRate: 'UTILITY_RATE',
  ePriceChg: 'PRICE_CHANGE', eComm: 'SERVICE_COMMUNICATION',
  eBillTpl: 'BILL_TEMPLATE',
  eMetered: 'METERED SERVICE', eFixed: 'FIXED-COST SERVICE',
};

for (const [eid, pos] of Object.entries(layout)) {
  const isGen = eid === 'eMetered' || eid === 'eFixed';
  cells.push(vertex(eid, entDef[eid], isGen ? S.genChild : S.entity, pos[0], pos[1], EW, EH));
}

// 3. Attributes, fanned out on one side of their entity
const groupedAttrs = attrs.reduce((acc, curr) => {
  const key = `${curr[0]}-${curr[3]}`;
  if (!acc[key]) acc[key] = [];
  acc[key].push(curr);
  return acc;
}, {});

for (const gk in groupedAttrs) {
  groupedAttrs[gk].forEach((attr, idx) => {
    const [entId, name, isKey, side] = attr;
    const [ex, ey] = layout[entId];
    const centerX = ex + EW / 2;
    const centerY = ey + EH / 2;

    const spread = Math.PI * 0.7;
    const baseAngles = { top: -Math.PI / 2, bottom: Math.PI / 2, left: Math.PI, right: 0 };
    const startAngle = baseAngles[side] - spread / 2;
    const step = groupedAttrs[gk].length > 1 ? spread / (groupedAttrs[gk].length - 1) : 0;
    const angle = startAngle + (idx * step);

    // An ellipse as wide as the entity keeps side attributes off the box;
    // a tight radius keeps them clear of neighbouring relationships.
    const ring = Math.floor(idx / 4) * 35;
    const ax = centerX + (EW / 2 + 70 + ring) * Math.cos(angle) - AW / 2;
    const ay = centerY + (85 + ring) * Math.sin(angle) - AH / 2;

    const aId = id();
    cells.push(vertex(aId, name, isKey ? S.attrKey : S.attr, ax, ay, AW, AH));
    cells.push(edgeCell(id(), entId, aId, isKey ? S.lineIdent : S.line));
  });
}

// 4. Relationships. A diamond goes at the midpoint between its entities, or
// the nearest free spot along that line (then beside it), so it never covers
// an entity, an attribute or another diamond.
const rect = (x, y, w, h) => ({ x, y, w, h });
const placed = [
  ...Object.values(layout).map(([x, y]) => rect(x, y, EW, EH)),
  ...cells.filter(c => c.includes('ellipse;')).map(c => {
    const [, x, y] = c.match(/x="([\d.e+-]+)" y="([\d.e+-]+)"/);
    return rect(+x, +y, AW, AH);
  }),
];
const GAP = 10;
const overlaps = (a, b) =>
  a.x < b.x + b.w + GAP && b.x < a.x + a.w + GAP && a.y < b.y + b.h + GAP && b.y < a.y + a.h + GAP;

function diamondSpot(p1, p2) {
  const c1 = [p1[0] + EW / 2, p1[1] + EH / 2];
  const c2 = [p2[0] + EW / 2, p2[1] + EH / 2];
  const len = Math.hypot(c2[0] - c1[0], c2[1] - c1[1]) || 1;
  const normal = [-(c2[1] - c1[1]) / len, (c2[0] - c1[0]) / len];
  for (const side of [0, 50, -50, 100, -100]) {
    for (const t of [0.5, 0.42, 0.58, 0.34, 0.66, 0.26, 0.74]) {
      const cx = c1[0] + (c2[0] - c1[0]) * t + normal[0] * side;
      const cy = c1[1] + (c2[1] - c1[1]) * t + normal[1] * side;
      const r = rect(cx - DW / 2, cy - DH / 2, DW, DH);
      if (!placed.some(b => overlaps(r, b))) return r;
    }
  }
  throw new Error('no free spot for a relationship: spread the layout');
}

rels.forEach(([rId, name, e1, c1, e2, c2]) => {
  const spot = diamondSpot(layout[e1], layout[e2]);
  placed.push(spot);
  cells.push(vertex(rId, name, S.rel, spot.x, spot.y, DW, DH));

  const l1 = id();
  cells.push(edgeCell(l1, e1, rId, S.relLine));
  cells.push(labelCell(l1, c1, "-0.5", 15, -15));

  const l2 = id();
  cells.push(edgeCell(l2, rId, e2, S.relLine));
  cells.push(labelCell(l2, c2, "0.5", 15, -15));
});

// 5. Generalization (total, exclusive): is_metered, decided by models.MeteredByType
cells.push(edgeCell(id(), 'eMetered', 'eUtility', S.genArrow));
cells.push(edgeCell(id(), 'eFixed', 'eUtility', S.genArrow));

// ── Output ───────────────────────────────────────────────
const xml = `<?xml version="1.0" encoding="UTF-8"?>
<mxfile host="app.diagrams.net" type="device" compressed="false">
  <diagram id="homelog-er" name="HomeLog ER">
    <mxGraphModel dx="4000" dy="4500" grid="1" gridSize="10" guides="1" tooltips="1" connect="1" arrows="1" fold="1" page="0" pageScale="1" pageWidth="3200" pageHeight="4500" math="0" shadow="0">
      <root>
        <mxCell id="0"/>
        <mxCell id="1" parent="0"/>
${cells.join('\n')}
      </root>
    </mxGraphModel>
  </diagram>
</mxfile>
`;

writeFileSync('er-diagram.drawio', xml, 'utf8');
console.log('✅ er-diagram.drawio generated.');
