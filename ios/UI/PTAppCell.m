#import "PTAppCell.h"
#import "PTAppIconView.h"
#import "PTFormat.h"
#import "PTTheme.h"

static const CGFloat kIcon = 58;

@implementation PTAppCell {
    PTAppIconView *_icon;
    UILabel *_name, *_detail, *_status;
}

- (instancetype)initWithStyle:(UITableViewCellStyle)style reuseIdentifier:(NSString *)reuseIdentifier {
    if ((self = [super initWithStyle:style reuseIdentifier:reuseIdentifier])) {
        _icon = [[PTAppIconView alloc] initWithSize:kIcon];
        _name = [PTTheme label:UIFontTextStyleHeadline weight:UIFontWeightSemibold color:UIColor.labelColor];
        _detail = [PTTheme label:UIFontTextStyleSubheadline weight:UIFontWeightRegular color:UIColor.secondaryLabelColor];
        _status = [PTTheme label:UIFontTextStyleFootnote weight:UIFontWeightRegular color:UIColor.secondaryLabelColor];
        _action = [PTActionButton buttonLarge:NO];
        UIStackView *texts = [[UIStackView alloc] initWithArrangedSubviews:@[_name, _detail, _status]];
        texts.axis = UILayoutConstraintAxisVertical;
        texts.spacing = 2;
        [texts setCustomSpacing:5 afterView:_detail];
        UIStackView *row = [[UIStackView alloc] initWithArrangedSubviews:@[_icon, texts, _action]];
        row.alignment = UIStackViewAlignmentCenter;
        row.spacing = 14;
        row.translatesAutoresizingMaskIntoConstraints = NO;
        [self.contentView addSubview:row];
        UILayoutGuide *m = self.contentView.layoutMarginsGuide;
        [NSLayoutConstraint activateConstraints:@[
            [row.leadingAnchor constraintEqualToAnchor:m.leadingAnchor],
            [row.trailingAnchor constraintEqualToAnchor:m.trailingAnchor],
            [row.topAnchor constraintEqualToAnchor:self.contentView.topAnchor constant:12],
            [row.bottomAnchor constraintEqualToAnchor:self.contentView.bottomAnchor constant:-12],
        ]];
        self.accessoryType = UITableViewCellAccessoryNone;
        self.separatorInset = UIEdgeInsetsMake(0, 20 + kIcon + 14, 0, 0);
    }
    return self;
}

+ (NSAttributedString *)statusOf:(PTApp *)app in:(PTCatalog *)catalog font:(UIFont *)font {
    NSString *symbol = nil, *text = nil;
    UIColor *color = UIColor.secondaryLabelColor;
    PTInstall *mine = [app installOn:catalog.device];
    switch ([app stateOn:catalog.device]) {
        case PTInstallCurrent: symbol = @"checkmark.circle.fill"; text = @"Auf diesem Gerät aktuell"; color = PTTheme.good; break;
        case PTInstallBehind:
            symbol = @"arrow.down.circle.fill";
            text = [NSString stringWithFormat:@"Hier Build %@ – Update verfügbar", mine.build];
            color = PTTheme.behind;
            break;
        case PTInstallUnknown: {
            NSUInteger current = 0, reported = 0;
            for (PTInstall *i in app.installs) {
                if (![catalog deviceWithID:i.device]) continue;
                reported++;
                if ([app stateOn:i.device] == PTInstallCurrent) current++;
            }
            if (!reported) text = @"Noch auf keinem Gerät gemeldet";
            else if (current == reported) {
                text = reported == 1 ? @"Auf 1 Gerät aktuell" : [NSString stringWithFormat:@"Auf allen %lu Geräten aktuell", (unsigned long)reported];
            } else text = [NSString stringWithFormat:@"Aktuell auf %lu von %lu Geräten", (unsigned long)current, (unsigned long)reported];
            symbol = @"rectangle.on.rectangle";
            break;
        }
    }
    NSMutableAttributedString *s = [NSMutableAttributedString new];
    UIImage *img = [[UIImage systemImageNamed:symbol withConfiguration:[UIImageSymbolConfiguration configurationWithFont:font]]
                    imageWithTintColor:color renderingMode:UIImageRenderingModeAlwaysOriginal];
    if (img) {
        NSTextAttachment *a = [NSTextAttachment new];
        a.image = img;
        [s appendAttributedString:[NSAttributedString attributedStringWithAttachment:a]];
        [s appendAttributedString:[[NSAttributedString alloc] initWithString:@" "]];
    }
    [s appendAttributedString:[[NSAttributedString alloc] initWithString:text]];
    [s addAttributes:@{NSFontAttributeName: font, NSForegroundColorAttributeName: color} range:NSMakeRange(0, s.length)];
    return s;
}

- (void)showApp:(PTApp *)app in:(PTCatalog *)catalog {
    DPRelease *r = app.current;
    [_icon showName:r.name icon:app.icon];
    _name.text = r.name;
    NSString *version = PTVersionText(r.version, r.build);
    _detail.text = app.published ? [NSString stringWithFormat:@"%@ · %@", version, PTDateText(app.published)] : version;
    _status.attributedText = [PTAppCell statusOf:app in:catalog font:_status.font];
    [_action showState:[app stateOn:catalog.device]];
    _action.accessibilityLabel = [NSString stringWithFormat:@"%@ %@", r.name, _action.configuration.attributedTitle.string ?: @""];
}

@end
